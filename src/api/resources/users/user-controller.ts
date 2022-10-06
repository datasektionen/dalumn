import { getContext, okResponse, protectedEndpoint } from '@/api/utils';
import { BanUserService, VerifyUserService } from '@/service';
import { Request, Response, Router } from 'express';

export class UserController {
  public get routes(): Router {
    const router = Router();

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
    router.post('/users/verify', protectedEndpoint(this.verify)); // TODO: Admin auth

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
    router.post('/users/ban', protectedEndpoint(this.ban)); // TODO: Admin auth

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
    router.post('/users/unban', protectedEndpoint(this.unban)); // TODO: Admin auth

    return router;
  }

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
}
