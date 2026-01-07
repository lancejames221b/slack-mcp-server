#!/bin/bash
cd /home/lj/dev/slack-todo/slack-mcp
set -a  # auto-export all variables
source .env
set +a
exec ./build/slack-mcp-server --transport sse
