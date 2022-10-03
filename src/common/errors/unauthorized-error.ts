export class UnauthorizedError extends Error {
  constructor(message?: string) {
    super(message ?? 'Not authenticated');
    this.name = 'UnauthorizedError';
  }
}
