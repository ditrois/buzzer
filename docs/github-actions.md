# GitHub Actions

CI runs on standard GitHub-hosted `ubuntu-latest` VMs for pushes and pull
requests. It does not use OVH/self-hosted runners. Standard hosted Actions
usage is free while this repository is public; larger paid runners are not used.

The full Go/frontend check suite and 30-minute job limit remain in place.
Run `node --test .github/scripts/github-hosted-ci.test.mjs` after workflow edits.
This CI performs tests/builds only and does not deploy the application.
