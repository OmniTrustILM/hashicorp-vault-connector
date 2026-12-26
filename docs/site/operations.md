---
sidebar_position: 5
---

# Operate the connector

## Monitor the connector

| Path | Content |
|---|---|
| `/v2/health`, `/v1/health` | Whether the connector answers |
| `/v2/health/liveness`, `/v2/health/readiness` | The probes of Kubernetes |
| `/v1/metrics` | Metrics for Prometheus. `requests_total` and `request_duration_seconds` count only the requests for secrets |

The health does not include the database or HashiCorp Vault. The platform can show the connector as healthy while Vault is unreachable, so watch the results of the operations as well.

The connector writes its log to the standard output. Every answer has the header `X-Correlation-ID`. For certificates and discoveries, most log lines of the request carry this value as `correlation_id`.

## Protect the database

The database of the connector holds the `Authorities`, with the role ID and the secret ID of AppRole in readable form. Restrict access to the database and to its backups. With Kubernetes and JWT/OIDC, it holds no credentials.

The database holds no secrets of the KV engine and no private keys.

## Back up the database

Back up the schema of the connector, `hvault` unless you changed `DATABASE_SCHEMA`. The platform refers to the `Authorities` in it: without them, it cannot manage the certificates. The database also holds copies of the discovered certificates, even after you delete a discovery. The secrets, and all certificates that were not discovered, are only in Vault, so back up Vault as well.

## Change the login

After you change the role ID, the secret ID or the role in Vault:

- For certificates, edit the `Authority` and enter the new values. The connector does not test the login when you change an `Authority`, so issue a test certificate afterwards.
- For secrets, update the `Secrets` that hold the role ID and the secret ID, or edit the `Vault`.

## Run several replicas

Several replicas can share one database. Set the number of replicas:

- Helm: `replicaCount: 2`
- Kubernetes Operator: `spec.replicas: 2`

A discovery runs in the replica that received it. If this pod stops, the discovery ends without the remaining certificates. Start it again.

The chart does not support autoscaling. From version 1.3.0 it ignores the `autoscaling` values and always sets the number of replicas, so remove an autoscaler of your own.

## Upgrade

1. Back up the database.
2. Wait until running discoveries are complete.
3. Install the new version:
   - With the Kubernetes Operator, change `spec.image.tag` and apply the resource.
   - With Helm, use the values of your installation. Remove `image.tag` and `image.digest` from them first if you did not set them on purpose: otherwise the old image stays in use. If your Helm release has another name, use it in the command.

     ```bash
     helm upgrade hashicorp-vault-connector \
       oci://hub.omnitrustregistry.com/ilm-helm/hashicorp-vault-connector \
       --version <VERSION> --namespace ilm --values values.yaml --wait
     ```

   - As part of the platform chart, upgrade the platform.

The connector updates its tables when it starts. To go back to an older version, stop the connector, restore the backup, and then install the older version.
