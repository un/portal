package config

import "errors"

var ErrConfigNotFound = errors.New("portalmap root config not found")
var ErrSuffixUnresolved = errors.New("suffix could not be resolved")
