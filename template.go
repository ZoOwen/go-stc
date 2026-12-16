// Package gostc embeds this repository's API skeleton so the go-stc command
// can generate new projects from it.
package gostc

import "embed"

// Module is the skeleton's module path, replaced in generated projects.
const Module = "github.com/zoowen/go-stc"

// Skeleton holds every file copied into a new project.
//
//go:embed .dockerignore .env.example .gitattributes .gitignore
//go:embed Dockerfile Makefile docker-compose.yml go.mod go.sum migrations
//go:embed cmd/api internal/config internal/database internal/handler
//go:embed internal/middleware internal/model internal/repository
//go:embed internal/router internal/service pkg
var Skeleton embed.FS
