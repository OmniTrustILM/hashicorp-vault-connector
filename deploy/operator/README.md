# Deploying hashicorp-vault-connector with the ILM operator

`hashicorp-vault-connector.connector.yaml` is a `Connector` resource for a cluster where the ILM operator runs. From it the operator renders a Deployment, a Service, a ServiceAccount and a NetworkPolicy, and registers the v2 interfaces of the connector with ILM Core. Use it instead of the Helm chart in [`deploy/charts/hashicorp-vault-connector`](../charts/hashicorp-vault-connector), not together with it.

## Prerequisites

- The ILM operator 1.1.0 or later and its `Connector` CRD.
- A PostgreSQL database, and a user that may create a schema in it.
- The Secret `hashicorp-vault-connector-credentials` in the namespace of the connector, with the keys `database_user` and `database_password`. [Prepare the deployment](../../docs/site/deployment/index.md#2-create-the-secret) shows how to create it. This manifest takes the address of the database from `spec.env`, not from the Secret.

## Apply the manifest

1. Replace the placeholders:

   | Placeholder | Value |
   |---|---|
   | `<NAMESPACE>` | Namespace of the connector, for example `ilm` |
   | `<IMAGE_TAG>` | Released version of the connector |
   | `<DATABASE_HOST>` | Host of the database, for example `postgres.ilm.svc` |
   | `<DATABASE_NAME>` | Name of the database, for example `hvault` |
   | `<ILM_CORE_API_URL>` | Base API URL of the platform with `/api` at the end, for example `http://core.ilm.svc.cluster.local:8080/api` |

2. If other workloads share the namespace, or the platform runs in another one, [restrict the network access](../../docs/site/deployment/operator.md#network-access) first: the connector does not authenticate its callers.
3. Apply it, and wait until the phase is `Running`:

   ```bash
   kubectl apply -f hashicorp-vault-connector.connector.yaml
   kubectl -n <NAMESPACE> get connector hashicorp-vault-connector
   ```

4. The operator registers the connector for secrets only. To manage certificates, [register it a second time](../../docs/site/deployment/operator.md#3-register-the-connector-for-certificates) by hand, with the version `v1`.

[Deploy with the Kubernetes Operator](../../docs/site/deployment/operator.md) describes the next steps, the NetworkPolicy, and what remains when the resource is deleted.
