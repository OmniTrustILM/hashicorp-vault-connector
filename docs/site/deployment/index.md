---
sidebar_position: 2
---

# Deployment

The connector is one container with a PostgreSQL database. Prepare the database and one Secret, then deploy with Helm or with the Kubernetes Operator.

## Before you begin

You need:

- the platform in version 2.21.0 or later
- a namespace in Kubernetes; the examples use `ilm`
- a PostgreSQL server, version 12 or later, that the cluster can reach
- network access from the cluster to the API of HashiCorp Vault

The image and the chart are public, so you need no registry account.

## 1. Prepare the database

Create a user and a database, or use an existing one. The user must be allowed to create a schema:

```sql
CREATE USER hvault WITH PASSWORD '<DB_PASSWORD>';
CREATE DATABASE hvault OWNER hvault;
```

On its first start, the connector creates the schema `hvault` and its tables.

## 2. Create the Secret

The Secret holds the address of the database and the credentials:

```bash
kubectl -n ilm create secret generic hashicorp-vault-connector-credentials \
  --from-literal=database_host=postgres.example.com \
  --from-literal=database_port=5432 \
  --from-literal=database_name=hvault \
  --from-literal=database_user=hvault \
  --from-literal=database_password='<DB_PASSWORD>'
```

## 3. Deploy the connector

| | [Helm](helm.md) | [Kubernetes Operator](operator.md) |
|---|---|---|
| You write | A values file | A `Connector` resource |
| Registration for secrets | By hand, or automatic if you set it | Automatic |
| Registration for certificates | By hand, or automatic if you set it | By hand |
| Network access | You switch on a NetworkPolicy in the values | The operator creates a NetworkPolicy |
| Requires | Helm 3.8 or later | Kubernetes Operator 1.1.0 or later |

### As part of the platform chart

If you installed the platform with its Helm chart, you can deploy the connector with it. It then uses the database of the platform, and is registered and upgraded together with the platform. The platform chart decides the version of the connector.

The connector uses the database in `global.database` of the platform values. If you set the database of ILM Core in another place, set the same values in `hashicorpVaultConnector.database`.

To deploy it:

1. Add this to the values of the platform, with the name of your platform release:

   ```yaml
   hashicorpVaultConnector:
     enabled: true
     networkPolicy:
       enabled: true
       ingress:
         - podSelector:
             matchLabels:
               app.kubernetes.io/name: platform-core
         - podSelector:
             matchLabels:
               batch.kubernetes.io/job-name: <PLATFORM_RELEASE>-register-connectors-job
         - podSelector:
             matchLabels:
               app.kubernetes.io/component: test-connection
   ```

   The policy [restricts the network access](helm.md#2-restrict-network-access) to ILM Core, to the job that registers the connectors, and to the pod that `helm test` starts.

   **Platform chart 2.21.0 ignores `networkPolicy`**, because it installs a version of the connector before 1.3.0. With this platform chart, create a NetworkPolicy of your own before you continue. It must select the pods with the label `app.kubernetes.io/name: hashicorp-vault-connector` and admit only the sources above, on port 8080. For the pod that `helm test` starts, use the label `app.kubernetes.io/name: hashicorp-vault-connector` instead, because this version of the connector does not set `app.kubernetes.io/component` on it.

2. Upgrade the platform.

   If the certificate of Vault comes from a private CA, add the CA to `global.trusted.certificates` of the platform values. If this value is set, the connector ignores `hashicorpVaultConnector.trusted.certificates`.

3. In the platform, open **Connectors** and approve `HashiCorp-Vault-Connector` for certificates and `HashiCorp-Vault-Connector-v2` for secrets.

Continue with [Prepare HashiCorp Vault](../prepare-vault/index.md).

## Sizing

<!-- ilm:sizing -->

Neither method sets resource requests by default. If your cluster needs them, request 30m CPU and 40M memory: with Helm in `image.resources`, with the Kubernetes Operator in `spec.resources`.
