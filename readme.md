# Go File Searcher

A concurrent file search tool written in Go that searches for text in files within a directory and its subdirectories.

## Features

- Searches for text in all files within a directory
- Recursively searches through subdirectories
- Uses multiple CPU cores for fast searching
- Simple command-line interface

## Usage

go run main.go <directory> <search_term>
Example: go run main.go ./documents "document"