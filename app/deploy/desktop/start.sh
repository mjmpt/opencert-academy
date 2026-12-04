#!/bin/sh
# Starts the OpenCert Academy offline edition from this folder.
cd "$(dirname "$0")" || exit 1
exec ./opencert-academy local "$@"
