---
name: github-administration
description: "USE FOR: default branch configuration, fork synchronization, Actions policy, workflow activation and organization profile settings. NOT FOR: editing repository contents, reviewing changes or diagnosing failed jobs."
---

# Administer GitHub settings

Read the current settings using the corresponding repository, organization or Actions permissions tool. Identify the exact owner and repository, and distinguish organization-wide policy from repository-specific configuration.

For updates, supply only the settings intended to change. Read back settings after the write and report any discrepancy. For fork synchronization, note that native upstream merging does not guarantee exact fast-forward parity. Do not use that operation for strict mirrors unless the desired ancestry has been established independently.

## Confirm changes before writing

Confirm the intended target and settings, especially changes that affect workflow permissions, default branches or an entire organization. Workflow dispatch may initiate existing workflow code with repository permissions; confirm the workflow and ref before dispatching.

## Empty results or failure

A successful response without a body is normal for some Actions operations. Read back the corresponding configuration when possible. If access is denied, report the missing authorization without attempting a different target or weakening policies. If synchronization conflicts, stop and report the conflict.
