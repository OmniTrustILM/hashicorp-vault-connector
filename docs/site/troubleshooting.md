---
sidebar_position: 6
---

# Troubleshooting

Start with the log of the connector. With Helm:

```bash
kubectl -n ilm logs deployment/hashicorp-vault-connector-deployment
```

With the Kubernetes Operator:

```bash
kubectl -n ilm logs deployment/hashicorp-vault-connector
```

## The connector does not start

| Symptom | Cause | Solution |
|---|---|---|
| The `Connector` resource has the phase `Failed`, and there is no pod | A Secret is missing | `kubectl -n ilm describe connector hashicorp-vault-connector` shows its name. [Create it](deployment/index.md#2-create-the-secret) |
| The pod is in `CreateContainerConfigError` | The Secret is missing, or it lacks one of its keys | [Create the Secret](deployment/index.md#2-create-the-secret) in the namespace of the connector |
| The log says `Database connection failed` with `connection refused` or a timeout | The connector does not reach the database | Check the host and the port in the Secret |
| `Database connection failed` with `server refused TLS connection` | The database has no TLS | Turn on TLS in the database, or set the [TLS mode](deployment/configuration.md) to `disable` |
| `Database connection failed` with `password authentication failed` | The credentials in the Secret are wrong | Correct the Secret and restart the pod |
| `Database migration failed` with `permission denied` | The database user may not create the schema | Make it the owner of the database, or grant it `CREATE` on the database |

## The platform does not reach the connector

| Symptom | Cause | Solution |
|---|---|---|
| The connector is offline in the platform | The URL is wrong, or a NetworkPolicy blocks ILM Core | Check the URL, and admit the pods of ILM Core |
| The `Connector` resource reports a failed registration with `404` | `/api` is missing in `platformUrl` | Add it and apply the resource again |
| The connector offers no authority or discovery provider | Only v2 is registered | [Register it as v1](overview.md#two-registrations) too |
| The connector offers no secret provider | Only v1 is registered | Register it as v2 too |

## The login to Vault fails

The platform shows `Failed to connect to vault` for an `Authority`, and the reason for a `Vault`. For an `Authority` with AppRole, find the reason in the log. With Kubernetes or JWT/OIDC, the log does not contain it: create a `Vault` with the same login, which shows the reason, or read the audit log of Vault.

| Reason | Solution |
|---|---|
| `invalid role or secret ID` | Enter the right values. The secret ID can also be expired |
| `invalid role name`, or `role ... could not be found` | Enter the name of the role in Vault as **Vault role** |
| `service account name not authorized`, `namespace not authorized` or `invalid subject (sub) claim` | Set the [service account](prepare-vault/authentication.md#the-service-account-of-the-connector) and the namespace of the connector in the role in Vault |
| `permission denied` with Kubernetes | Vault may not review the tokens. Grant its service account the cluster role `system:auth-delegator` |
| `invalid audience` | Set `audience` or `bound_audiences` in Vault to the [audience of the token](prepare-vault/authentication.md#find-the-issuer-and-the-audience) |
| `certificate signed by unknown authority` | [Trust the CA](deployment/helm.md#trust-a-private-ca) of Vault |
| `no such host`, `connection refused` or a timeout | Check the URL, and the network access from the pod of the connector to Vault |
| The login for secrets worked before and now fails, but certificates still work | With Kubernetes and JWT/OIDC, the connector reads its token for secrets only when it starts, and the token can expire. Restart the pod |
| Kubernetes and JWT/OIDC are not offered | The pod has no service account token. Turn on `automountServiceAccountToken` for its service account |

## Certificates

| Symptom | Cause | Solution |
|---|---|---|
| A PKI secrets engine or a role is not in the list | The policy does not allow it | Check the [policy](prepare-vault/pki.md#3-create-the-policy) for the path of the engine |
| Issuing fails with a message about a name that is not allowed | The role does not allow a name in the request | Change the request, or `allowed_domains` of the role |
| Issuing fails because the common name is missing | The role requires one | Turn off [`require_cn`](prepare-vault/pki.md#common-name) in the role |
| A discovery finds no or too few certificates | It still runs, it failed, or the certificates are not stored in Vault | If the log shows neither `Discovery completed` nor an error, check `pki/certs` in the [policy](prepare-vault/pki.md#3-create-the-policy). See also [Discover certificates](integration-guide/certificates.md#4-discover-certificates) and [`no_store`](prepare-vault/pki.md#store-the-certificates) |

## Secrets

| Symptom | Cause | Solution |
|---|---|---|
| The platform shows `zero mount points listed for given credentials` | The login may not use any KV secrets engine | Check the [policy](prepare-vault/kv.md#2-create-the-policy) |
| `Secret already exists.` | Something is already at this path in Vault | Choose another name or path, or remove the entry in Vault. If nothing is at this path, Vault refused the request for another reason: read the audit log of Vault |
| `Authorization failed.` | The policy does not allow the path | Compare the policy with the [path of the secret](integration-guide/secrets.md#3-create-a-secret) |
| Reading a secret fails with `Operation failed.` | The fields in Vault do not fit the type of the secret | Restore the [fields](integration-guide/secrets.md#fields-in-vault) in Vault |
