#!/usr/bin/env bash
set -euo pipefail

echo "Running terraform validate...🧨"

if ! command -v terraform >/dev/null 2>&1; then
  echo "Error: terraform is not installed or not in PATH.💥"
  echo "Install it on macOS with:"
  echo "  brew install terraform"
  echo ""
  exit 1
fi

# Per-environment Terraform working directories. terraform validate runs
# inside each of these.
TF_ENV_DIRS=(
  "environments/global"
  "environments/sandbox"
  "environments/pre-production"
  "environments/production"
)

# Shared / non-env-specific Terraform paths. A change here can affect any
# environment that consumes the module, so we validate every env.
TF_SHARED_DIRS=(
  "modules"
)

REPO_ROOT="$(git rev-parse --show-toplevel 2>/dev/null || pwd)"

# Determine which .tf files are changing in this push. For a pre-push hook,
# the relevant set is "commits on HEAD that aren't yet on the upstream
# tracking branch" — git diff @{u}..HEAD. If no upstream is configured
# (typical for a brand-new branch's first push), fall back to comparing
# against origin/main.
get_changed_files() {
  local upstream
  if upstream="$(git rev-parse --abbrev-ref --symbolic-full-name '@{u}' 2>/dev/null)"; then
    git diff --name-only "${upstream}..HEAD" 2>/dev/null || true
    return
  fi

  local base
  if base="$(git merge-base HEAD origin/main 2>/dev/null)"; then
    git diff --name-only "${base}..HEAD" 2>/dev/null || true
    return
  fi
}

scope_unknown=false
if ! git rev-parse --abbrev-ref --symbolic-full-name '@{u}' >/dev/null 2>&1 \
     && ! git merge-base HEAD origin/main >/dev/null 2>&1; then
  scope_unknown=true
fi

changed_tf_files=()
while IFS= read -r line; do
  [ -z "$line" ] && continue
  [[ "$line" == *.tf ]] || continue
  changed_tf_files+=("$line")
done < <(get_changed_files)

# Classify changes: per-env (only validate that env) vs shared/unknown
# (validate all envs to be safe). Uses a plain indexed array + contains
# helper instead of an associative array, since macOS ships bash 3.2
# which doesn't support `declare -A`.
envs_seen=()
validate_all=false
shared_change=""

contains() {
  local needle="$1"
  shift
  local item
  for item in "$@"; do
    [ "$item" = "$needle" ] && return 0
  done
  return 1
}

for f in "${changed_tf_files[@]+"${changed_tf_files[@]}"}"; do
  matched=""

  for env_dir in "${TF_ENV_DIRS[@]}"; do
    if [[ "$f" == "$env_dir"/* ]]; then
      matched="env:$env_dir"
      break
    fi
  done

  if [ -z "$matched" ]; then
    for shared_dir in "${TF_SHARED_DIRS[@]}"; do
      if [[ "$f" == "$shared_dir"/* ]]; then
        matched="shared:$shared_dir"
        break
      fi
    done
  fi

  case "$matched" in
    env:*)
      env_hit="${matched#env:}"
      if ! contains "$env_hit" "${envs_seen[@]+"${envs_seen[@]}"}"; then
        envs_seen+=("$env_hit")
      fi
      ;;
    shared:*)
      validate_all=true
      shared_change="${matched#shared:}"
      ;;
    *)
      # .tf file outside any known root — treat as shared for safety.
      validate_all=true
      shared_change="$f"
      ;;
  esac
done

# Decide what to validate.
envs_to_validate=()
if [ "$scope_unknown" = true ]; then
  envs_to_validate=("${TF_ENV_DIRS[@]}")
  echo "Could not determine push scope (no upstream and no origin/main); validating all environments."
elif [ "$validate_all" = true ]; then
  envs_to_validate=("${TF_ENV_DIRS[@]}")
  echo "Detected change in shared Terraform path (${shared_change}); validating all environments."
elif [ "${#envs_seen[@]}" -eq 0 ]; then
  echo "No Terraform changes in tracked directories. Skipping terraform validate.✅"
  exit 0
else
  # Preserve TF_ENV_DIRS order in the output.
  for env_dir in "${TF_ENV_DIRS[@]}"; do
    if contains "$env_dir" "${envs_seen[@]}"; then
      envs_to_validate+=("$env_dir")
    fi
  done
  echo "Detected Terraform changes in:"
  for d in "${envs_to_validate[@]}"; do
    echo "  - $d"
  done
fi

# Use an isolated TF_DATA_DIR per env so we never touch a developer's
# existing .terraform/ directory (which may already be initialized against
# the real remote S3 backend). The trap ensures the scratch dir is removed
# on any exit path: success, set -e failure, or signal (Ctrl+C, SIGTERM).
SCRATCH_ROOT="$(mktemp -d -t bearlyawake-tfvalidate.XXXXXX)"
cleanup() {
  rm -rf "$SCRATCH_ROOT"
}
trap cleanup EXIT INT TERM HUP

failed_dirs=()

for dir in "${envs_to_validate[@]}"; do
  abs_dir="${REPO_ROOT}/${dir}"

  if [ ! -d "$abs_dir" ]; then
    echo "Skipping ${dir}: directory does not exist."
    continue
  fi

  if ! compgen -G "${abs_dir}/*.tf" >/dev/null; then
    echo "Skipping ${dir}: no .tf files found."
    continue
  fi

  echo ""
  echo "Validating ${dir}..."

  scratch_data_dir="${SCRATCH_ROOT}/$(echo "$dir" | tr '/' '_')"
  mkdir -p "$scratch_data_dir"

  if ! (
    cd "$abs_dir" \
      && TF_DATA_DIR="$scratch_data_dir" terraform init \
           -backend=false \
           -input=false \
           -no-color >/dev/null \
      && TF_DATA_DIR="$scratch_data_dir" terraform validate -no-color
  ); then
    echo "❌ terraform validate failed in ${dir}"
    failed_dirs+=("$dir")
  else
    echo "✅ ${dir} validated"
  fi
done

if [ "${#failed_dirs[@]}" -ne 0 ]; then
  echo ""
  echo "Error: terraform validate failed in the following directories:💥"
  for d in "${failed_dirs[@]}"; do
    echo "  - $d"
  done
  exit 1
fi

echo ""
echo "terraform validate passed ✅"
