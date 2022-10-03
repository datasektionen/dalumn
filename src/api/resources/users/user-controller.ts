import { getContext, okResponse, protectedEndpoint } from '@/api/utils';
import { VerifyUserService } from '@/service';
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
     *       content: *verifyUsersContent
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

    return router;
  }

  private verify = async (req: Request, res: Response) => {
    const ids = req.body;
    const service = new VerifyUserService(getContext());
    const updated = await service.verify(ids);

    return okResponse(res, { count: updated });
  };
}
