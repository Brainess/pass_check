package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func search_location(location_dir string) (map[string]struct{}) {
	re := regexp.MustCompile(`(?m)^\s*location\s+(?:=|~\*|~|\^~)?\s*([^\s\{]+)`)

	paths := make(map[string]struct{})

	files, err := os.ReadDir(location_dir)
	if err != nil {
		fmt.Println("Ошибка чтения каталога:", err)
		os.Exit(2)
	}

	for _, f := range files {
		if f.IsDir() {
			continue
		}

		data, err := os.ReadFile(filepath.Join(location_dir, f.Name()))
		if err != nil {
			fmt.Printf("не удалось прочитать %s: %v\n", f.Name(), err)
			continue
		}

		matches := re.FindAllStringSubmatch(string(data), -1)
		for _, m := range matches {
			if len(m) > 1 {
				path := strings.TrimRight(m[1], "/")
				paths[path] = struct{}{}
			}
		}
	}

	if len(paths) == 0 {
		fmt.Println("не найдено ни одного location")
		os.Exit(2)
	}

	return paths
}

func auth_check(paths map[string]struct{}, url string) bool {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	all401 := true

	for p := range paths {
		fullUrl := strings.TrimRight(url, "/") + p
		resp, err := client.Get(fullUrl)
		if err != nil {
			fmt.Printf("%s error: %v\n", fullUrl, err)
			all401 = false
			continue
		}
		_, _ = io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode == http.StatusUnauthorized {
			fmt.Printf("%s ok\n", fullUrl)
		} else {
			fmt.Printf("%s %d %s\n", fullUrl, resp.StatusCode, http.StatusText(resp.StatusCode))
			all401 = false
		}
	}

	return all401
}

func main(){
	default_directory := "/etc/nginx/sites-available/"
	baseURL := "http://labai.sblabs.ru"

	list_of_paths := search_location(default_directory)

	if auth_check(list_of_paths, baseURL) {
		os.Exit(0)
	} else {
		os.Exit(1)
	}
}