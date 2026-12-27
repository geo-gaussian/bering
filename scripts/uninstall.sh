#!/bin/sh

# Uninstall Bering from the destination directory.
set -eu

destination=${1:?destination directory required}
binary_name=${2:?installed name required}

rm -f "$destination/$binary_name"
