---
sidebar_position: 3
---

# Configuration reference

The connector reads its settings from environment variables when it starts. The address of HashiCorp Vault and the login are not among them: you enter them in the platform.

| Method | Where to set a variable |
|---|---|
| Helm | The chart value in the table |
| Kubernetes Operator | `spec.env` of the `Connector` resource, or `spec.secretRefs` for a value from the Secret |

<!-- ilm:parameters -->

| Variable | Default | Helm chart value | Description |
|---|---|---|---|
| `DATABASE_HOST` | `localhost` | `existingSecret`, key `database_host` | Host of the PostgreSQL database |
| `DATABASE_PORT` | `5432` | `existingSecret`, key `database_port` | Port of the database |
| `DATABASE_NAME` | none, required | `existingSecret`, key `database_name` | Name of the database |
| `DATABASE_USER` | none, required | `existingSecret`, key `database_user` | User of the database |
| `DATABASE_PASSWORD` | none, required | `existingSecret`, key `database_password` | Password of the database user |
| `DATABASE_SSL_MODE` | `require` | `database.sslMode`, which is `disable` by default | [TLS mode](https://www.postgresql.org/docs/current/libpq-ssl.html#LIBPQ-SSL-PROTECTION) of the connection to the database: `disable`, `allow`, `prefer`, `require`, `verify-ca` or `verify-full` |
| `DATABASE_SCHEMA` | `hvault` | `database.schema` | Schema of the connector in the database |
| `DATABASE_PROPS` | empty | `additionalEnv.variables` | Further parameters of the connection, separated by spaces, such as `connect_timeout=10` |
| `LOG_LEVEL` | `INFO` | `logging.level` | Level of the log: `DEBUG`, `INFO`, `WARN`, `ERROR`, `PANIC` or `FATAL`. The connector uses `INFO` if it does not know the value |
| `SERVER_PORT` | `8080` | `service.port` | Port the connector listens on. With the Kubernetes Operator, set `spec.service.port` to the same value |

<!-- /ilm:parameters -->

## Set a variable that has no chart value

Add it to `additionalEnv.variables`:

```yaml
additionalEnv:
  variables:
    - name: DATABASE_PROPS
      value: connect_timeout=10
```

## Use a proxy

If the connector reaches Vault through a proxy, set `httpsProxy` and `noProxy` in the values of the chart. With the Kubernetes Operator, set `HTTPS_PROXY` and `NO_PROXY` in `spec.env`.

## Database credentials in the chart values

Without `existingSecret`, the chart creates the Secret `hashicorp-vault-connector-secret` from its `database` values. Helm then keeps the password in its release history, so prefer your own Secret. Your Secret must have another name than this one. After you change the password in the values and upgrade, restart the pod yourself.

Without `existingSecret`, the chart also connects through the PgBouncer of the platform, at `pg-bouncer-service:5432`. To use `database.host` and `database.port` instead, set `global.database.pgBouncer.enabled` to `false`.
