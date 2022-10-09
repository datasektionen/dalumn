import { ConflictError, InternalServerError, NotFoundError } from '@/common';

export const catchErrors = async <T>(fn: () => Promise<T>) => {
  try {
    return await fn();
  } catch (err) {
    throw handleError(err);
  }
};

const handleError = (error: any): Error => {
  // https://www.prisma.io/docs/reference/api-reference/error-reference
  switch (error.code) {
    // TODO: Check error codes

    case 'P2002': // Unique constraint failed on the {constraint}
      return new ConflictError(
        error.meta ? `Entity with provided ${error.meta?.target[0]} already exists.` : undefined
      );

    case 'P2025': // An operation failed because it depends on one or more records that were required but not found. {cause}
      return new NotFoundError(error.meta.cause ? error.meta.cause : undefined);

    default:
      return new InternalServerError(error.message);
  }
};
