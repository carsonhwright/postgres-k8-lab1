#!/usr/bin/env bash
#

MODEL=demo

kubectl run pgclient -n $MODEL -it --image=postgres:16 --restart=Never -- bash
