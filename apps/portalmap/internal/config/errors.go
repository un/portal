package config

import "errors"

var ErrConfigNotFound = errors.New("portalmap root config not found")
var ErrSuffixUnresolved = errors.New("suffix could not be resolved")
var ErrSuffixCollision = errors.New("suffix sources collide")
var ErrRepoNotFound = errors.New("working directory is not inside a git repository")
var ErrServicePackageNotFound = errors.New("service package.json not found")
var ErrServicePackageNameMissing = errors.New("service package.json is missing name")
var ErrWorkspacePackageNameMissing = errors.New("workspace package.json is missing name")
