# Go Piscine Exercises

A collection of Go programming exercises completed during my Learn2Earn training. The repository focuses on implementing foundational functions, algorithms, data structures, and small command-line utilities.

## Topics explored

- Strings, runes, and numeric conversions
- Arrays, slices, sorting, and iteration
- Recursion and algorithmic problem-solving
- Linked lists and binary trees
- Searching and tree traversal
- Basic command-line programs and shell exercises

## Requirements

- Go 1.22 or later.
- No third-party Go dependencies.

## Run checks

From the repository root:

```bash
go test ./...
go vet ./...
```

This repository is an exercise collection rather than one standalone application. Many source files implement individual functions in the `piscine` package; small command-line exercises live in their own subdirectories.

## Representative implementations

- `Abort` — returns the median of five integers.
- `BasicAtoi` — converts a digit string to an integer.
- `BTreeInsertData` — inserts values into a binary search tree and maintains parent links.

The test suite covers these representative functions. The remaining exercises are still being expanded with focused tests.

## Project structure

```text
.
├── *.go
├── boolean/
├── cat/
├── doop/
├── displayfile/
├── go.mod
├── piscine_test.go
└── README.md
```

## Author

Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince) · [LinkedIn](https://linkedin.com/in/prince-ofuru-solomon)

*Learning repository documenting Go fundamentals and problem-solving practice.*
