const STAGE_RANK = {
  alpha: 0,
  beta: 1,
  rc: 2,
};

export function selectCompatibleVersion(client, serverSupported) {
  const clientSupportedSet = new Set(client.supportedVersions);
  const shared = serverSupported.filter((version) => clientSupportedSet.has(version));

  const minCompatible = parseVersion(client.minimumCompatibleVersion);
  const compatible = shared.filter((version) => compareVersion(parseVersion(version), minCompatible) >= 0);
  if (compatible.length === 0) {
    return null;
  }

  compatible.sort((a, b) => compareVersion(parseVersion(b), parseVersion(a)));

  if (compatible.includes(client.preferredVersion)) {
    return client.preferredVersion;
  }

  return compatible[0];
}

function parseVersion(version) {
  const match = /^v(\d+)(alpha|beta|rc)(\d+)$/.exec(version);
  if (!match) {
    throw new Error(`invalid version: ${version}`);
  }

  return {
    major: Number(match[1]),
    stage: match[2],
    stageIndex: Number(match[3]),
  };
}

function compareVersion(a, b) {
  if (a.major !== b.major) {
    return a.major - b.major;
  }

  const stageDelta = STAGE_RANK[a.stage] - STAGE_RANK[b.stage];
  if (stageDelta !== 0) {
    return stageDelta;
  }

  return a.stageIndex - b.stageIndex;
}
