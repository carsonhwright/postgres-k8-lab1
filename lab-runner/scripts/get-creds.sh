#!/usr/bin/env bash
set -euo pipefail

juju run data-integrator/leader get-credentials --format=json 2>/dev/null