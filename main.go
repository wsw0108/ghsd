package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type GithubContent struct {
	Type        string `json:"type"` // "file" or "dir"
	Name        string `json:"name"`
	Path        string `json:"path"`
	DownloadURL string `json:"download_url"`
}

func getGithubContents(owner, repo, branch, dir, token string) ([]GithubContent, error) {
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, repo, dir, branch)
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub API error: %s", resp.Status)
	}
	var contents []GithubContent
	dec := json.NewDecoder(resp.Body)
	err = dec.Decode(&contents)
	return contents, err
}

func downloadFile(url, outPath, token string) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("download error: %s", resp.Status)
	}
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, resp.Body)
	return err
}

func downloadDir(owner, repo, branch, rootDir, dir, outDir, token string) error {
	contents, err := getGithubContents(owner, repo, branch, dir, token)
	if err != nil {
		return err
	}
	for _, item := range contents {
		switch item.Type {
		case "file":
			localPath := filepath.Join(outDir, strings.TrimPrefix(item.Path, rootDir+"/"))
			fmt.Printf("Downloading file: %s -> %s\n", item.Path, localPath)
			err := os.MkdirAll(filepath.Dir(localPath), 0o755)
			if err != nil {
				return err
			}
			err = downloadFile(item.DownloadURL, localPath, token)
			if err != nil {
				return err
			}
		case "dir":
			fmt.Printf("Entering directory: %s\n", item.Path)
			err := downloadDir(owner, repo, branch, rootDir, item.Path, outDir, token)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func main() {
	repoFlag := flag.String("repo", "", "GitHub repo (owner/repo)")
	branch := flag.String("branch", "main", "Branch name")
	subdir := flag.String("dir", "", "Subdirectory to download")
	outDir := flag.String("out", "./output", "Output directory")
	token := flag.String("token", "", "GitHub token (optional)")
	flag.Parse()

	if *repoFlag == "" || *subdir == "" {
		fmt.Println("Usage: ghsd -repo owner/repo -dir path/to/subdir [-branch main] [-out ./output] [-token ghp_XXXX]")
		os.Exit(1)
	}
	parts := strings.SplitN(*repoFlag, "/", 2)
	if len(parts) != 2 {
		fmt.Println("Invalid repo format. Should be owner/repo")
		os.Exit(1)
	}
	owner, repo := parts[0], parts[1]
	err := downloadDir(owner, repo, *branch, *subdir, *subdir, *outDir, *token)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Download complete.")
}
