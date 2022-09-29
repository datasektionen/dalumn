import { ConflictError, InternalServerError } from '@/common';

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
      return new ConflictError(error.message);

    default:
      return new InternalServerError(error.message);
  }
};
