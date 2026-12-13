#!/usr/bin/env bash

find ./scripts/git_hooks/ -type f -not -iname '*.sh' -exec cp '{}' '.git/hooks/' ';'
