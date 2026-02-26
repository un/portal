# Route Key Contract

Canonical routing identity is the 4-tuple:

`(org_id, network_id, server_node_id, remote_port)`

## Canonical String Form

For logging, indexing, and map keys, use this normalized form:

`<org_id>/<network_id>/<server_node_id>/<remote_port>`

Example:

`org_01/net_alpha/node_api_01/3000`

## Validation and Normalization Rules

1. Required fields: all four tuple values must be present.
2. `org_id`, `network_id`, `server_node_id`:
   - Trim leading/trailing whitespace.
   - Normalize to lowercase ASCII.
   - Must match regex: `^[a-z0-9][a-z0-9_-]{1,62}$`.
3. `remote_port`:
   - Integer range `1..65535`.
4. Delimiter safety:
   - `/` is not allowed in ID fields via regex.
5. No implicit defaults:
   - Missing IDs or port `0` are invalid.

## Valid Examples

- Input: `( "ORG_01", "Net_Alpha", "Node_API_01", 3000 )`
  - Normalized: `( "org_01", "net_alpha", "node_api_01", 3000 )`
  - Canonical: `org_01/net_alpha/node_api_01/3000`
- Input: `( "org9", "n1", "node-1", 443 )`
  - Canonical: `org9/n1/node-1/443`

## Invalid Examples

- `( "", "net_alpha", "node_api_01", 3000 )` -> missing `org_id`
- `( "org_01", "net alpha", "node_api_01", 3000 )` -> space in `network_id`
- `( "org_01", "net_alpha", "node/api", 3000 )` -> illegal `/` in `server_node_id`
- `( "org_01", "net_alpha", "node_api_01", 0 )` -> invalid port

## Isolation Guarantee

Route lookup and active-port mutation keys must always use the full normalized 4-tuple.
Using any strict subset (for example `network_id + port`) is forbidden because it can collide across tenants and nodes.
