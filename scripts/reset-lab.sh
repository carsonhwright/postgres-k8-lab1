#!/usr/bin/env bash
set -euo pipefail
MODEL=demo

# Tear down
juju destroy-model "$MODEL" --destroy-storage --no-prompt
while kubectl get ns "$MODEL" >/dev/null 2>&1; do sleep 2; done

# Bring back up
juju add-model "$MODEL"
juju deploy postgresql-k8s --channel=16/stable --trust -n 3
juju deploy data-integrator --config database-name=labdb
juju integrate data-integrator postgresql-k8s

# Wait until it's ready
juju wait-for application postgresql-k8s --query='status=="active"' --timeout=20m
juju wait-for application data-integrator --query='status=="active"' --timeout=10m
juju status

# New credentials
juju run data-integrator/leader get-credentials

