export class NotImplementedError extends Error {
  constructor(message?: string) {
    super(message ?? 'Not Implemented');
    this.name = 'NotImplementedError';
  }
}
