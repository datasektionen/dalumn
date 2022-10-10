import { ForbiddenError, UnauthorizedError } from '@/common';
import { Permission } from '@/types';
import { NextFunction, Request, Response } from 'express';
import { hasPermission } from './authorization-helper';
import { getContext } from './context-helper';

export const endpoint = (endpointFn: (req: Request, res: Response) => Promise<any>) => {
  return (req: Request, res: Response, next: NextFunction) => {
    endpointFn(req, res).catch((error) => next(error));
  };
};

/**
 * Protects endpoints. Always check that the user is logged in, verified and the user's ban status.
 *
 * Rejects unauthenticated, unverified or banned users.
 *
 * If requiredPermission is provided, it also checks if the user has the required permission. Rejects users with not enough permissions.
 */
export const protectedEndpoint = (
  endpointFn: (req: Request, res: Response) => Promise<any>,
  requiredPermission?: Permission
) => {
  // TODO: Context breaks if this func is async. Look into why
  return (req: Request, res: Response, next: NextFunction) => {
    const ctx = getContext();

    if (!ctx.userId) throw new UnauthorizedError();
    if (!ctx.userVerified) throw new ForbiddenError('User is not verified.');
    if (ctx.userBanned) throw new ForbiddenError('User is banned.');

    // If requiredPermission is specified, check permissions
    if (requiredPermission) {
      const userPermissions = ctx.userPermissions;
      const hasAccess = hasPermission(userPermissions, requiredPermission);
      if (!hasAccess) {
        throw new ForbiddenError(`Unauthorized. You lack the required "${requiredPermission}" permission.`);
      }
    }

    endpointFn(req, res).catch((error) => next(error));
  };
};
