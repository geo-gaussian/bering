#!/bin/sh

# Install Bering into the destination directory.
set -eu

binary_path=${1:?source binary required}
destination=${2:?destination directory required}
binary_name=${3:?installed name required}

install -m 755 "$binary_path" "$destination/$binary_name"
