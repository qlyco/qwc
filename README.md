# qwc: web composer

## overview

qwc (pronounced as quick) is a simple and minimal static-site generator (SSG).

## usage

1. Install the latest version of qwc via `go install github.com/qlyco/qwc@latest`.
2. Run the following commands:
```
qwc init                          initialize a new qwc site in the current folder
qwc build [--url URL]             build the qwc site into output/
qwc serve [--port N] [--url URL]  build the qwc site and serve it on localhost for testing
qwc version                       print the qwc version
qwc help                          print this help section
```
3. You can also use qwc as a library.
