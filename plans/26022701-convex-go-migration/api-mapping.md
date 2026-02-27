# Legacy-to-Convex-Go API Mapping

## Call mapping

- `legacyClient.ValidateSession(token)`
  - New: `convex.Client.Query(ctx, "auth.validateSession", args)`
  - Args: `{token}`
  - Result shape: object `{org_id,node_id,subject}` decoded from `convex.Value.Raw()`.

- `legacyClient.QueryMapping(token,key)`
  - New: `Query("mapping.get", {token,key})`
  - Result shape: object `{key,target_id,lease_id,is_enabled}`.

- `legacyClient.ListMappingsByNetwork(token,org,network)`
  - New: `Query("mapping.listByNetwork", {token,org_id,network_id})`
  - Result shape: array of mapping objects.

- `legacyClient.QueryPolicy(token,key)`
  - New: `Query("policy.get", {token,key})`
  - Result shape: object `{allow,scope}`.

- `legacyClient.UpsertActivePort(token,port)`
  - New: `Mutation("activePort.upsert", {token,port})`
  - Result shape: ignored.

- `legacyClient.DeleteActivePort(token,key,advertiser)`
  - New: `Mutation("activePort.delete", {token,key,advertiser})`
  - Result shape: ignored.

- `legacyClient.ListActivePorts(token,scope)`
  - New: `Query("activePort.list", {token,scope})`
  - Result shape: array of active-port objects.

- `legacyClient.RenewLease(token,org,renewal)`
  - New: `Mutation("lease.renew", {token,org_id,renewal})`
  - Result shape: object `{lease_id,expires_at_ms}`.

- `legacyClient.Subscribe(token,scope,cursor)`
  - New: `Subscribe("events.subscribe", {token,scope,cursor})`
  - Update payload shape: single event object `{topic,version,payload_base64}` per update.

## Type differences to handle

- New client returns `convex.FunctionResult` + `convex.Value` payloads; adapter must decode from dynamic maps/slices.
- Error surface includes plain errors and `convex.ConvexError`; adapter translates both into stable `BackendError` codes.
- Realtime is `QuerySubscription` updates instead of direct typed event channel.

## Known gaps tracked

- Reconnect replay (`version > cursor`) must be implemented in adapter stream loop.
- The backend function payload schema is now explicit and validated in adapter DTO decoders.
