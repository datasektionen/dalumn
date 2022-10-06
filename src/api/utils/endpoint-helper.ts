import { ForbiddenError, UnauthorizedError } from '@/common';
import { NextFunction, Request, Response } from 'express';
import { getContext } from './context-helper';

export const endpoint = (endpointFn: (req: Request, res: Response) => Promise<any>) => {
  return (req: Request, res: Response, next: NextFunction) => {
    endpointFn(req, res).catch((error) => next(error));
  };
};

export const protectedEndpoint = (endpointFn: (req: Request, res: Response) => Promise<any>) => {
  // TODO: Context breaks if this func is async. Look into why
  return (req: Request, res: Response, next: NextFunction) => {
    const ctx = getContext();

    if (!ctx.userId) throw new UnauthorizedError();
    if (!ctx.userVerified) throw new ForbiddenError('User is not verified.');
    if (ctx.userBanned) throw new ForbiddenError('User is banned.');

    // TODO: Authorization

    endpointFn(req, res).catch((error) => next(error));
  };
};
