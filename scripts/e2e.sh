#!/usr/bin/env bash

SCRIPT_DIR="$(CDPATH= cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/utils.sh"

trap "fail_trap" EXIT
set -e
cd "$SCRIPT_DIR/.."
make PROVIDER_TOKEN=$PROVIDER_TOKEN WORKFLOW_ACCESS_TOKEN=$WORKFLOW_ACCESS_TOKEN local.build
installFileFromLocal
echo
echo "helm-kanvas-snapshot is installed at ${HELM_PLUGIN_DIR}/bin/helm-kanvas-snapshot"
echo
echo "See https://github.com/$PROJECT_GH#readme for more information on getting started."