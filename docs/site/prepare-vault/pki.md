---
sidebar_position: 1
sidebar_label: PKI secrets engine
---

# Set up the PKI secrets engine

If you already have a PKI secrets engine with a CA, continue with [the role](#2-create-a-role).

## 1. Enable the engine

This example creates a test CA in Vault. For production, follow the [documentation of the PKI secrets engine](https://developer.hashicorp.com/vault/docs/secrets/pki), and use an intermediate CA.

```bash
vault secrets enable -path=pki pki
vault secrets tune -max-lease-ttl=87600h pki
vault write pki/root/generate/internal common_name="Example CA" ttl=87600h
```

You can enable several engines at different paths. If an engine has several issuers, `issuer_ref` of the role selects the one that signs. Without it, Vault uses the default issuer.

## 2. Create a role

A role defines which certificates Vault issues:

```bash
vault write pki/roles/server \
  allowed_domains=example.com allow_subdomains=true \
  max_ttl=2160h
```

Three settings matter for the platform.

### Common name

The connector sends the common name of the certificate request to Vault. Some clients, such as `certbot`, send requests without one. To accept them, turn off [`require_cn`](https://developer.hashicorp.com/vault/api-docs/secret/pki#require_cn) in the role.

### Subject alternative names

Vault takes them from the certificate request. Keep [`use_csr_sans`](https://developer.hashicorp.com/vault/api-docs/secret/pki#use_csr_sans) turned on, which is the default.

### Store the certificates

Keep [`no_store`](https://developer.hashicorp.com/vault/api-docs/secret/pki#no_store) turned off, which is the default. Vault does not keep the certificates of a role with `no_store`, so the platform cannot discover them.

## 3. Create the policy

Save this as `ilm-pki-policy.hcl`. If your engine has another path, replace `pki` in each line:

```hcl
# Find roles and read their settings
path "pki/roles" {
  capabilities = ["list"]
}
path "pki/roles/*" {
  capabilities = ["read"]
}

# Issue and renew certificates with every role
path "pki/sign/*" {
  capabilities = ["create", "update"]
}

# Revoke certificates
path "pki/revoke" {
  capabilities = ["update"]
}

# Discover certificates
path "pki/certs" {
  capabilities = ["list"]
}
```

To allow only some roles, replace `pki/sign/*` with one path per role, such as `pki/sign/server`.

Then create the policy:

```bash
vault policy write ilm-pki ilm-pki-policy.hcl
```

Next, [set up a login](authentication.md).
