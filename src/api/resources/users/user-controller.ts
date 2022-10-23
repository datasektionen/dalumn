import { getContext, noContentResponse, okResponse, paginatedResponse, protectedEndpoint } from '@/api/utils';
import { getPaginationOptions } from '@/api/utils/pagination-helper';
import { BanUserService, GetUserService, UpdateUserService, VerifyUserService } from '@/service';
import { IUser } from '@/types';
import { Request, Response, Router } from 'express';
import { UserMapper } from './user-mapper';

export class UserController {
  public get routes(): Router {
    const router = Router();

    /**
     * @openapi
     * /users:
     *   get:
     *     summary: Get a list of users
     *     operationId: getUsers
     *     security:
     *       - cookieAuth: []
     *     parameters:
     *       - *skipQueryParam
     *       - *takeQueryParam
     *       - *orderByQueryParam
     *       - *roleIdQueryParam
     *       - *verifiedQueryParam
     *       - *bannedQueryParam
     *     responses:
     *       200:
     *         description: The request was successful.
     *         content: *userContent
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *     tags:
     *       - Users
     */
    router.get('/users', protectedEndpoint(this.getMany));

    /**
     * @openapi
     * /users/verify:
     *   post:
     *     summary: Verify users
     *     operationId: verifyUsers
     *     security:
     *       - cookieAuth: []
     *     requestBody:
     *       required: true
     *       content: *idListObject
     *     responses:
     *       200:
     *         description: The request was successful.
     *         content: *countObject
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *     tags:
     *       - Users
     */
    router.post('/users/verify', protectedEndpoint(this.verify, 'user.verify'));

    /**
     * @openapi
     * /users/ban:
     *   post:
     *     summary: Ban users
     *     operationId: banUsers
     *     security:
     *       - cookieAuth: []
     *     requestBody:
     *       required: true
     *       content: *idListObject
     *     responses:
     *       200:
     *         description: The request was successful.
     *         content: *countObject
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *     tags:
     *       - Users
     */
    router.post('/users/ban', protectedEndpoint(this.ban, 'user.ban'));

    /**
     * @openapi
     * /users/unban:
     *   post:
     *     summary: Unban users
     *     operationId: unbanUsers
     *     security:
     *       - cookieAuth: []
     *     requestBody:
     *       required: true
     *       content: *idListObject
     *     responses:
     *       200:
     *         description: The request was successful.
     *         content: *countObject
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *     tags:
     *       - Users
     */
    router.post('/users/unban', protectedEndpoint(this.unban, 'user.ban'));

    /**
     * @openapi
     * /users/set-role/{userId}/{roleId}:
     *   put:
     *     summary: Set role of a user
     *     operationId: setRoleUsers
     *     security:
     *       - cookieAuth: []
     *     parameters:
     *       - *userIdPathParam
     *       - *roleIdPathParam
     *     responses:
     *       204: *noContentResponse
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *       404: *notFoundResponse
     *     tags:
     *       - Users
     */
    router.put('/users/set-role/:userId/:roleId', protectedEndpoint(this.setRole, 'user.manage_roles'));

    /**
     * @openapi
     * /users/clear-role/{id}:
     *   delete:
     *     summary: Clears the role of a user
     *     operationId: clearRoleUsers
     *     security:
     *       - cookieAuth: []
     *     parameters:
     *       - *idPathParam
     *     responses:
     *       204: *noContentResponse
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *       404: *notFoundResponse
     *     tags:
     *       - Users
     */
    router.delete('/users/clear-role/:id', protectedEndpoint(this.clearRole, 'user.manage_roles'));

    return router;
  }

  private getMany = async (req: Request, res: Response) => {
    const pagination = getPaginationOptions<IUser>(req, UserMapper.isProperty);

    const service = new GetUserService(getContext());
    const data = await service.getMany(pagination);

    return paginatedResponse<IUser>(res, '/users', data, UserMapper.toUserDto);
  };

  private verify = async (req: Request, res: Response) => {
    const ids = req.body;
    const service = new VerifyUserService(getContext());
    const updated = await service.verify(ids);

    return okResponse(res, { count: updated });
  };

  private ban = async (req: Request, res: Response) => {
    const ids = req.body;
    const service = new BanUserService(getContext());
    const updated = await service.ban(ids);

    return okResponse(res, { count: updated });
  };

  private unban = async (req: Request, res: Response) => {
    const ids = req.body;
    const service = new BanUserService(getContext());
    const updated = await service.unban(ids);

    return okResponse(res, { count: updated });
  };

  private setRole = async (req: Request, res: Response) => {
    const { userId, roleId } = req.params;
    const service = new UpdateUserService(getContext());
    await service.setRole(userId, roleId);
    return noContentResponse(res);
  };

  private clearRole = async (req: Request, res: Response) => {
    const { id } = req.params;
    const service = new UpdateUserService(getContext());
    await service.clearRole(id);
    return noContentResponse(res);
  };
}
