---
sidebar_position: 2
---

# Manage secrets

Connect a KV secrets engine and create a first secret.

## Before you begin

You need:

- the connector, registered as v2 and approved
- a [KV secrets engine](../prepare-vault/kv.md) with a policy
- a [login](../prepare-vault/authentication.md) with this policy

## 1. Create the `Vault`

Create a [`Vault`](https://docs.otilm.com/docs/certificate-key/concept-design/core-components/vault) that uses the connector, with these attributes:

| Attribute | Required | Description |
|---|---|---|
| Vault URL | Yes | Address of Vault without a path, such as `https://vault.example.com:8200` |
| Vault namespace | No | Namespace in Vault Enterprise, such as `team-a` |
| Please select an authentication method | Yes | The login that you prepared. Kubernetes and JWT/OIDC are in the list only if the connector runs with a service account token |
| Vault role | For Kubernetes and JWT/OIDC | Name of the role in Vault, such as `vault-connector-role`. There is no default |
| AppRole ID, AppRole Secret | For AppRole | Two `Secrets` of the platform that hold the role ID and the secret ID. Their type must be `Generic` or `API Key` |

For AppRole, the two `Secrets` must exist before. The authentication method must be enabled at its default path in Vault: `kubernetes`, `jwt` or `approle`.

## 2. Create the `Vault Profile`

Create a [`Vault Profile`](https://docs.otilm.com/docs/certificate-key/concept-design/core-components/vault-profile) for the `Vault`:

| Attribute | Required | Description |
|---|---|---|
| Vault mount point | Yes | The KV secrets engine. The list contains the engines that the login may use |
| Secret path prefix | No | Path for all secrets of this profile, such as `ilm` |

## 3. Create a `Secret`

Create a [`Secret`](https://docs.otilm.com/docs/certificate-key/concept-design/core-components/secret) in the `Vault Profile`:

| Attribute | Required | Description |
|---|---|---|
| Relative secret path | No | Path of this secret below the prefix, such as `web` |

The connector joins the parts to the path in Vault. For the prefix `ilm`, the path `web` and the name `database`, read the secret in the engine `kv` with:

```bash
vault kv get -mount=kv ilm/web/database
```

If something already exists at this path, the connector does not overwrite it, and the platform reports an error. This is also the case if you deleted the entry in Vault, but Vault KV version 2 still keeps its versions.

## Fields in Vault

An application that reads the secrets directly from Vault finds these fields:

| Type of the secret | Fields |
|---|---|
| Basic Authentication | `username`, `password` |
| API Key, JWT Token, Generic | `content` |
| Secret Key | `content`, in Base64 |
| Private Key | `content`, in PEM |
| Key Store | `content` in Base64, `password`, and `key-store-type`, which is `PKCS12` or `JKS` |
| Key-Value | Your own keys |

Do not change these fields in Vault. The connector cannot read a secret whose fields do not fit its type.

## Delete a secret

When you delete a `Secret` in the platform, the connector deletes the entry in Vault. With KV version 2, it deletes all versions of it, and they cannot be recovered.

If a step fails, see [Troubleshooting](../troubleshooting.md).
