package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ReleaseInfo describes the latest release discovered from GitHub Releases.
type ReleaseInfo struct {
	Version     string
	Tag         string
	Name        string
	Notes       string
	HTMLURL     string
	PublishedAt time.Time
}

// ErrNoReleasesPublished is returned when the repository has no GitHub Releases yet.
var ErrNoReleasesPublished = errors.New("no published releases yet")

// CheckGitHubRelease checks GitHub's latest release endpoint for ownerRepo (e.g. "cuikaipeng/kapok").
// Returns (release, true, nil) when a strictly newer version exists,
// (release, false, nil) when currentVersion is already up to date.
func CheckGitHubRelease(ctx context.Context, ownerRepo, currentVersion string, client *http.Client) (*ReleaseInfo, bool, error) {
	if ownerRepo == "" {
		return nil, false, errors.New("repository not configured")
	}
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	endpoint := "https://api.github.com/repos/" + ownerRepo + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Kapok-Editor/"+currentVersion)

	resp, err := client.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, false, ErrNoReleasesPublished
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var payload struct {
		TagName     string    `json:"tag_name"`
		Name        string    `json:"name"`
		Body        string    `json:"body"`
		HTMLURL     string    `json:"html_url"`
		PublishedAt time.Time `json:"published_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, false, err
	}
	ver := strings.TrimPrefix(strings.TrimSpace(payload.TagName), "v")
	info := &ReleaseInfo{
		Version:     ver,
		Tag:         payload.TagName,
		Name:        payload.Name,
		Notes:       payload.Body,
		HTMLURL:     payload.HTMLURL,
		PublishedAt: payload.PublishedAt,
	}
	newer := CompareSemver(ver, currentVersion) > 0
	return info, newer, nil
}

// CompareSemver compares two semantic versions (with optional "v" prefix and "-prerelease").
// Returns 1 if a > b, -1 if a < b, 0 if equal.
func CompareSemver(a, b string) int {
	aCore, aPre := splitVersion(a)
	bCore, bPre := splitVersion(b)
	for i := range 3 {
		if aCore[i] != bCore[i] {
			if aCore[i] > bCore[i] {
				return 1
			}
			return -1
		}
	}
	// Release > prerelease when core versions match.
	switch {
	case aPre == "" && bPre != "":
		return 1
	case aPre != "" && bPre == "":
		return -1
	default:
		return strings.Compare(aPre, bPre)
	}
}

func splitVersion(v string) ([3]int, string) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	corePart, pre, _ := strings.Cut(v, "-")
	parts := strings.Split(corePart, ".")
	var nums [3]int
	for i := 0; i < len(parts) && i < 3; i++ {
		n, _ := strconv.Atoi(parts[i])
		nums[i] = n
	}
	return nums, pre
}
