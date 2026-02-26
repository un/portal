import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

import Ajv2020 from "ajv/dist/2020.js";

import { decodeFrame, encodeFrame } from "../src/codec.mjs";
import { selectCompatibleVersion } from "../src/negotiation.mjs";

const ajv = new Ajv2020({ allErrors: true, strict: false });

function loadSchema(fileName) {
  const schemaPath = join(process.cwd(), "schemas", "v0alpha1", fileName);
  return JSON.parse(readFileSync(schemaPath, "utf8"));
}

test("encode/decode round trip for OPEN_STREAM", () => {
  const frame = {
    message_type: "OPEN_STREAM",
    protocol_version: "v0alpha1",
    request_id: "req_abc12345",
    stream_id: "stream_abc12345",
    route_key: {
      org_id: "org_01",
      network_id: "net_01",
      server_node_id: "node_01",
      remote_port: 3000,
    },
    client_identity: {
      subject: "user_01",
      session_id: "session_12345678",
    },
  };

  const encoded = encodeFrame(frame);
  const decoded = decodeFrame(encoded);

  assert.deepEqual(decoded, frame);
});

test("OPEN_STREAM payload validates against schema", () => {
  const validate = ajv.compile(loadSchema("open-stream.schema.json"));
  const payload = {
    message_type: "OPEN_STREAM",
    protocol_version: "v0alpha1",
    request_id: "req_abc12345",
    stream_id: "stream_abc12345",
    route_key: {
      org_id: "org_01",
      network_id: "net_01",
      server_node_id: "node_01",
      remote_port: 3000,
    },
    client_identity: {
      subject: "user_01",
      session_id: "session_12345678",
    },
  };

  assert.equal(validate(payload), true, JSON.stringify(validate.errors));
});

test("invalid CLOSE payload fails predictably", () => {
  const validate = ajv.compile(loadSchema("close.schema.json"));
  const invalidPayload = {
    message_type: "CLOSE",
    protocol_version: "v0alpha1",
    stream_id: "stream_abc12345",
    reason: "INVALID_REASON",
    retryable: false,
  };

  assert.equal(validate(invalidPayload), false);
  assert.ok(Array.isArray(validate.errors));
  assert.ok(validate.errors.some((err) => err.keyword === "enum"));
});

test("version negotiation picks highest compatible version", () => {
  const selected = selectCompatibleVersion(
    {
      supportedVersions: ["v0alpha1", "v0beta1", "v0rc1"],
      preferredVersion: "v0beta1",
      minimumCompatibleVersion: "v0alpha1",
    },
    ["v0alpha1", "v0rc1"],
  );

  assert.equal(selected, "v0rc1");
});

test("version negotiation returns null when no compatible version exists", () => {
  const selected = selectCompatibleVersion(
    {
      supportedVersions: ["v0alpha1"],
      preferredVersion: "v0alpha1",
      minimumCompatibleVersion: "v0alpha1",
    },
    ["v1alpha1"],
  );

  assert.equal(selected, null);
});
