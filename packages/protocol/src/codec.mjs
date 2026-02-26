export function encodeFrame(frame) {
  return Buffer.from(JSON.stringify(frame), "utf8");
}

export function decodeFrame(frameBytes) {
  return JSON.parse(Buffer.from(frameBytes).toString("utf8"));
}
