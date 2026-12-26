---
sidebar_position: 2
sidebar_label: KV secrets engine
---

# Set up the KV secrets engine

## 1. Enable the engine

The connector supports both versions of the [KV secrets engine](https://developer.hashicorp.com/vault/docs/secrets/kv):

| Version | When to use it |
|---|---|
| 2 | Recommended. Vault keeps earlier versions of each secret |
| 1 | When you do not need earlier versions. An update replaces the secret |

```bash
vault secrets enable -path=kv -version=2 kv
```

You can enable several engines at different paths. The connector finds out the version by itself. Do not turn on `cas_required` for an engine of version 2: the connector cannot update secrets in it.

## 2. Create the policy

Save this as `ilm-kv-policy.hcl`. If your engine has another path, replace `kv` in each line.

### KV version 2

```hcl
# Create, read and update secrets
path "kv/data/*" {
  capabilities = ["create", "read", "update"]
}

# Delete secrets with all their versions
path "kv/metadata/*" {
  capabilities = ["delete"]
}
```

### KV version 1

```hcl
path "kv/*" {
  capabilities = ["create", "read", "update", "delete"]
}
```

### Create it

```bash
vault policy write ilm-kv ilm-kv-policy.hcl
```

To allow only a part of the engine, add the path before the asterisk, such as `kv/data/ilm/*`. Use the same path as [**Secret path prefix**](../integration-guide/secrets.md#2-create-the-vault-profile) in the platform.

Next, [set up a login](authentication.md).
