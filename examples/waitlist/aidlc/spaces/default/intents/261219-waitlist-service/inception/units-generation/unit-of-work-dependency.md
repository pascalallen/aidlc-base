# Unit Dependencies: Waitlist Service

## Dependency Graph

There is one Unit, so the graph has one node and no edge.

```mermaid
flowchart TD
    U1[u1-waitlist-service]
```

Text fallback: `u1-waitlist-service` depends on no other Unit.

```yaml
units:
  - name: u1-waitlist-service
    kind: service
    depends_on: []
```

## Integration Points

- Inside `u1-waitlist-service`, infrastructure implements the ports declared by domain and application: the repository, the reader and the clock.
- Outside the Unit, the only integration is PostgreSQL, reached through `database/sql`. No other Unit and no other service is called.

## Parallel Development Opportunities

None. With one Unit there is no set of Units to build at the same time.

## Skeleton

The first resolved Unit is `u1-waitlist-service`, and it is the whole integrated slice: it runs against an empty database, applies its migrations and serves every route.
