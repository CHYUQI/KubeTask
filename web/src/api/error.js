export class APIError extends Error {
  constructor(message, status, translationKey, translationParams) {
    super(message);
    this.name = "APIError";
    this.status = status;
    this.translationKey = translationKey;
    this.translationParams = translationParams;
  }
}

export function localizedError(key, params = {}) {
  const error = new Error(key);
  error.translationKey = key;
  error.translationParams = params;
  return error;
}
