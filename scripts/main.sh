#!/bin/bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"
source "$SCRIPT_DIR/1 setup-variables.sh"
printf '\n\n'
sleep 5

source scripts/2\ resource-group.sh
printf '\n\n'
sleep 5

source scripts/3\ service-bus.sh
printf '\n\n'
sleep 5

source scripts/4\ postgresql-database.sh
printf '\n\n'
sleep 5

psql "$POSTGRES_CONN" -f migrations/001_init_schema.sql
printf '\n\n'
sleep 5

source scripts/5\ container-registry.sh
printf '\n\n'
sleep 5

source scripts/6\ key-vault.sh
printf '\n\n'
sleep 5

source scripts/7\ application-insights.sh
printf '\n\n'
sleep 5

source scripts/8\ configuration-file.sh
printf '\n\n'
sleep 5

source scripts/9\ connection-info.sh
printf '\n\n'
sleep 5

source scripts/10\ verification.sh
printf '\n\n'
sleep 5

source scripts/11\ azure-deployment.sh
printf '\n\n'
sleep 5

source scripts/12\ container-instance.sh
printf '\n\n'
sleep 5

source scripts/13\ azure-dashboard.sh
printf '\n\n'
echo "🎉 Full infrastructure provisioning and deployment complete!"
