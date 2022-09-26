import { InternalServerError, NotFoundError } from '@/common';

export const catchErrors = async <T>(fn: () => Promise<T>) => {
  try {
    return await fn();
  } catch (err) {
    throw handleError(err);
  }
};

const handleError = (error: any): Error => {
  console.log(error);
  switch (error.constructor) {
    // TODO: Check error codes
    default:
      return new InternalServerError(error.message);
  }
};
