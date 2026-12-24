---
name: despliegue-index
description: Google Cloud setup, permissions, image, deployment, smoke test and teardown.
---

# Deployment

Google Cloud setup, permissions, image, deployment, smoke test and teardown.

**Source of truth:** [06-despliegue.md](../../docs/specs/06-despliegue.md)

## Focus

- Resources are created only when the author asks at that moment.
- Least privilege and no service account keys.
- The first deployment runs in `shadow` mode.
- Pending confirmations must survive a new revision.

## Related

- [Architecture](../arquitectura/index.md)
- [Agent and tools](../agente/index.md)

Back to the [vault index](../index.md).
