package pagination

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/qlyco/qwc/core/internal/collections"
	"github.com/qlyco/qwc/core/internal/files"
	"github.com/qlyco/qwc/core/internal/resources"
)

type Paginator struct {
	Items           collections.Collection
	PageNumber      int
	TotalPages      int
	FirstPageURL    string
	LastPageURL     string
	PreviousPageURL string
	NextPageURL     string
	PageURLs        []string
}

type PageLink struct {
	Number  int
	URL     string
	Current bool
}

func (paginator *Paginator) Pages(radius ...int) []PageLink {
	around := 0

	if len(radius) > 0 {
		around = max(radius[0], 0)
	}

	around = min(around, paginator.TotalPages)
	firstNumber := max(paginator.PageNumber-around, 1)
	lastNumber := min(paginator.PageNumber+around, len(paginator.PageURLs))
	links := []PageLink{}

	for number := firstNumber; number <= lastNumber; number++ {
		links = append(links, PageLink{
			Number:  number,
			URL:     paginator.PageURLs[number-1],
			Current: number == paginator.PageNumber,
		})
	}

	return links
}

type Page struct {
	OutputPath string
	URL        string
	Paginator  *Paginator
	Group      *collections.Group
}

func OutputPath(firstOutputPath string, pageNumber int) string {
	if pageNumber == 1 {
		return firstOutputPath
	}

	return filepath.Join(
		filepath.Dir(firstOutputPath),
		resources.PageDirName,
		strconv.Itoa(pageNumber),
		resources.IndexFileName,
	)
}

func Build(rootDir string, firstOutputPath string, items collections.Collection, pageSize int) ([]Page, error) {
	if filepath.Base(firstOutputPath) != resources.IndexFileName {
		return nil, fmt.Errorf(resources.ErrPaginatedPageNotIndex, files.PageURL(rootDir, firstOutputPath))
	}

	if pageSize < 1 {
		pageSize = resources.PageSizeDefault
	}

	totalPages := max(1, (len(items)+pageSize-1)/pageSize)
	outputPaths := make([]string, totalPages)
	pageURLs := make([]string, totalPages)

	for index := range totalPages {
		outputPaths[index] = OutputPath(firstOutputPath, index+1)
		pageURLs[index] = files.PageURL(rootDir, outputPaths[index])
	}

	pages := make([]Page, totalPages)

	for index := range totalPages {
		start := index * pageSize
		end := min(start+pageSize, len(items))

		paginator := &Paginator{
			Items:        items[start:end],
			PageNumber:   index + 1,
			TotalPages:   totalPages,
			FirstPageURL: pageURLs[0],
			LastPageURL:  pageURLs[totalPages-1],
			PageURLs:     pageURLs,
		}

		if index > 0 {
			paginator.PreviousPageURL = pageURLs[index-1]
		}

		if index < totalPages-1 {
			paginator.NextPageURL = pageURLs[index+1]
		}

		pages[index] = Page{
			OutputPath: outputPaths[index],
			URL:        pageURLs[index],
			Paginator:  paginator,
		}
	}

	return pages, nil
}
