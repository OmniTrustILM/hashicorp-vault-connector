# Postman collection

Try the API of the connector by hand, without the platform: issue, discover and revoke a certificate, and create, read and delete a secret. HashiCorp Vault and the database are local containers.

| File | Content |
|---|---|
| `hashicorp-vault-connector.postman_collection.json` | The requests, in five folders |
| `hashicorp-vault-connector.postman_environment.json` | The variables, with test values only |

## 1. Start the connector, a database and Vault

```sh
docker network create hvault
```

```sh
docker run -d --rm --name hvault-db --network hvault \
  -e POSTGRES_DB=hvault -e POSTGRES_USER=hvault -e POSTGRES_PASSWORD=local-test \
  postgres:18-alpine
```

```sh
docker run -d --rm --name hvault-server --network hvault \
  -e VAULT_DEV_ROOT_TOKEN_ID=local-test -e VAULT_TOKEN=local-test \
  -e VAULT_ADDR=http://127.0.0.1:8200 \
  hashicorp/vault
```

Set up a PKI secrets engine with a test CA and a role, a KV secrets engine, and an AppRole login:

```sh
docker exec -i hvault-server sh -e <<'EOF'
vault secrets enable -max-lease-ttl=8760h pki
vault write pki/root/generate/internal common_name="Example Test CA" ttl=8760h
vault write pki/roles/server allowed_domains=example.com allow_subdomains=true
vault secrets enable -version=2 kv
vault policy write connector - <<'POLICY'
path "pki/*" { capabilities = ["create", "read", "update", "list"] }
path "kv/*" { capabilities = ["create", "read", "update", "delete", "list"] }
POLICY
vault auth enable approle
vault write auth/approle/role/connector token_policies=connector
vault write auth/approle/role/connector/role-id role_id=local-test-role
vault write auth/approle/role/connector/custom-secret-id secret_id=local-test-secret
EOF
```

```sh
docker run -d --name hvault-connector --network hvault --restart on-failure \
  -p 127.0.0.1:8080:8080 \
  -e DATABASE_HOST=hvault-db -e DATABASE_NAME=hvault -e DATABASE_SSL_MODE=disable \
  -e DATABASE_USER=hvault -e DATABASE_PASSWORD=local-test \
  hub.omnitrustregistry.com/ilm/hashicorp-vault-connector:develop-latest
```

The connector listens on `http://localhost:8080` after a few seconds. Everything is lost when the containers stop. To try your own build, use the tag of your image.

## 2. Set the variables

Import both files into Postman and select the environment. The defaults work for the containers above.

| Variable | Purpose |
|---|---|
| `connectorUrl` | Address of the connector |
| `vaultUrl` | Address of Vault, as the connector sees it |
| `roleId`, `secretId` | The AppRole login |
| `pkiEngine`, `pkiRole` | The PKI secrets engine and its role. The role must allow `www.example.com` |
| `kvEngine` | The KV secrets engine |
| All others | Set by the requests, new for every run |

> **Warning:** The requests issue a certificate and write to the KV secrets engine. Do not use a production Vault.

## 3. Run the requests

Run the folders in order:

1. **Connector:** information, functions and health.
2. **Certificates:** creates an authority, issues a certificate, discovers it and revokes it.
3. **Secrets:** checks the login, and creates, updates and reads a secret.
4. **Errors:** requests that the connector refuses.
5. **Clean up:** deletes the secret, the discovery and the authority. The certificate stays in Vault.

To run everything from the command line, use [newman](https://github.com/postmanlabs/newman):

```sh
npx newman run docs/postman/hashicorp-vault-connector.postman_collection.json \
  -e docs/postman/hashicorp-vault-connector.postman_environment.json
```

## 4. Stop the containers

```sh
docker rm -f hvault-connector hvault-server hvault-db
```

```sh
docker network rm hvault
```
