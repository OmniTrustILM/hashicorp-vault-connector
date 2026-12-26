---
sidebar_position: 3
---

# Prepare HashiCorp Vault

The connector needs a secrets engine, a policy and a login in Vault. These pages show the commands of the Vault CLI. Run them as a Vault administrator.

| Step | For certificates | For secrets |
|---|---|---|
| 1 | [Set up the PKI secrets engine](pki.md) | [Set up the KV secrets engine](kv.md) |
| 2 | [Set up a login](authentication.md) | [Set up a login](authentication.md) |

If you use both, one login with both policies is enough. Two logins keep the permissions apart.

The connector must reach the API of Vault, usually on port 8200. If the certificate of Vault comes from a private CA, [let the connector trust this CA](../deployment/helm.md#trust-a-private-ca).
