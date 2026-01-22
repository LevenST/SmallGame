#!/bin/bash
NAMESPACE="${1:-codebase_b55_app}"
docker build -t "$NAMESPACE" .