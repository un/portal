const TOKEN_PATTERN =
  /Bearer\s+[A-Za-z0-9._~+\-/=]+|(?:access_token|refresh_token|bootstrap_token|control_token|token|authorization)=([^&\s]+)/gi;

export function redactSensitiveText(input: string): string {
  const value = input.trim();
  if (value === "") {
    return "";
  }
  return value.replace(TOKEN_PATTERN, "<redacted>");
}
