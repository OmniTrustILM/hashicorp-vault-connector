---
sidebar_position: 1
---

# Manage certificates

Connect a PKI secrets engine, issue a first certificate, and discover the existing ones.

## Before you begin

You need:

- the connector, registered as v1 and approved
- a [PKI secrets engine](../prepare-vault/pki.md) with a role and a policy
- a [login](../prepare-vault/authentication.md) with this policy

## 1. Create the `Authority`

Create an [`Authority`](https://docs.otilm.com/docs/certificate-key/concept-design/core-components/authority) that uses the connector and the kind `HVault`, with these attributes:

| Attribute | Required | Description |
|---|---|---|
| Vault URL | Yes | Address of Vault without a path, such as `https://vault.example.com:8200` |
| Authentication method | Yes | The login that you prepared |
| Role ID, Role Secret | For AppRole | The role ID and the secret ID |
| Vault Role | No | For Kubernetes and JWT/OIDC: name of the role in Vault. The default is `vault-connector-role` |
| Mount Path | No | Path of the authentication method in Vault, if it is not the default one |

The connector logs in to Vault when you create the `Authority`. If the login fails, the `Authority` is not created. A later change is saved without this test.

## 2. Create the `RA Profile`

Create an [`RA Profile`](https://docs.otilm.com/docs/certificate-key/concept-design/core-components/ra-profile) for the `Authority`, and enable it:

| Attribute | Description |
|---|---|
| PKI secret engine | The engine that issues the certificates. The list contains the engines that the login may use |
| Role | The role in this engine |

Create one `RA Profile` for each role that you want to use.

## 3. Issue a certificate

Request a certificate with the `RA Profile`. The connector asks for no further attributes. The names in the request must be allowed by the role in Vault.

You can also use the `RA Profile` with the [protocols of the platform](https://docs.otilm.com/docs/certificate-key/protocols/overview), such as ACME.

## 4. Discover certificates

A discovery reads all certificates that Vault has stored. Create a [`Discovery`](https://docs.otilm.com/docs/certificate-key/concept-design/modules/discovery) that uses the connector and the kind `HVault`:

| Attribute | Required | Description |
|---|---|---|
| Vault | Yes | The `Authority` of step 1 |
| PKI secrets engines | No | The engines to read. If you select none, the connector reads all engines that the login may use |

> **Check the result.** The connector reports a discovery as completed while it still reads certificates, and also when it fails. The platform can then show too few certificates, or none. Compare the number of certificates with [the list in Vault](#compare-with-vault), and read the [log of the connector](../troubleshooting.md).

### Compare with Vault

```bash
vault list pki/certs
```

If a step fails, see [Troubleshooting](../troubleshooting.md).
