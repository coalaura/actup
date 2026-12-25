package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coalaura/semver"
)

const fetchWorkers = 4

type Release struct {
	Version semver.SemVer
	Tag     string
	Commit  string
}

type commitResponse struct {
	SHA string `json:"sha"`
}

var client = &http.Client{
	Timeout: 5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func FetchLatestReleases(ctx context.Context, workflows []Workflow, pin bool) (map[string]Release, error) {
	repositories := actionRepositories(workflows)

	results := make(map[string]Release, len(repositories))

	if len(repositories) == 0 {
		return results, nil
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	jobs := make(chan string, len(repositories))

	var (
		waitGroup sync.WaitGroup
		mutex     sync.Mutex
	)

	workerCount := min(fetchWorkers, len(repositories))

	for range workerCount {
		waitGroup.Go(func() {
			for repository := range jobs {
				if ctx.Err() != nil {
					return
				}

				latest, err := FetchLatestRelease(ctx, repository, pin)
				if err != nil {
					cancel(fmt.Errorf("%s: %w", repository, err))

					return
				}

				mutex.Lock()
				results[repository] = latest
				mutex.Unlock()
			}
		})
	}

	for repository := range repositories {
		jobs <- repository
	}

	close(jobs)
	waitGroup.Wait()

	err := context.Cause(ctx)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func FetchLatestRelease(ctx context.Context, name string, pin bool) (Release, error) {
	tag, err := fetchLatestTag(ctx, name)
	if err != nil {
		return Release{}, err
	}

	version, err := semver.ParseSemVer(tag, true)
	if err != nil {
		return Release{}, fmt.Errorf("parse release version: %w", err)
	}

	release := Release{
		Version: version,
		Tag:     tag,
	}

	if pin {
		release.Commit, err = fetchCommit(ctx, name, tag)
		if err != nil {
			return Release{}, fmt.Errorf("resolve tag %s: %w", tag, err)
		}
	}

	return release, nil
}

func fetchLatestTag(ctx context.Context, name string) (string, error) {
	url := fmt.Sprintf("https://github.com/%s/releases/latest", name)

	request, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	response, err := client.Do(request)
	if err != nil {
		return "", err
	}

	err = response.Body.Close()
	if err != nil {
		return "", fmt.Errorf("close response: %w", err)
	}

	if response.StatusCode < http.StatusMultipleChoices || response.StatusCode >= http.StatusBadRequest {
		return "", errors.New(response.Status)
	}

	target := response.Header.Get("Location")
	if target == "" {
		return "", errors.New("no location header")
	}

	slash := strings.LastIndexByte(target, '/')
	if slash == -1 || slash == len(target)-1 {
		return "", fmt.Errorf("invalid location header: %q", target)
	}

	return target[slash+1:], nil
}

func fetchCommit(ctx context.Context, name, tag string) (string, error) {
	// Qualify the tag so a branch with the same name cannot supply the commit.
	url := fmt.Sprintf("https://api.github.com/repos/%s/commits/tags/%s", name, tag)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	response, err := client.Do(request)
	if err != nil {
		return "", err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", errors.New(response.Status)
	}

	var commit commitResponse

	err = json.NewDecoder(response.Body).Decode(&commit)
	if err != nil {
		return "", fmt.Errorf("decode commit: %w", err)
	}

	if !isCommitSHA(commit.SHA) {
		return "", errors.New("invalid commit SHA")
	}

	return commit.SHA, nil
}

func isCommitSHA(ref string) bool {
	return len(ref) == 40 && strings.Trim(ref, "0123456789abcdefABCDEF") == ""
}

func actionRepositories(workflows []Workflow) map[string]struct{} {
	repositories := make(map[string]struct{})

	for index := range workflows {
		actions := workflows[index].Actions

		for actionIndex := range actions {
			repositories[actions[actionIndex].Parent] = struct{}{}
		}
	}

	return repositories
}
