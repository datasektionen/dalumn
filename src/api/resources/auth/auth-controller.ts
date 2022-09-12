import { endpoint } from '@/api/utils';
import { NotImplementedError } from '@/common';
import { Request, Response, Router } from 'express';

export class AuthController {
  public get routes(): Router {
    const router = Router();

    /**
     * @openapi
     * /auth/login/{provider}:
     *  get:
     *    summary: Start a login request
     *    responses:
     *      301:
     *        description: Redirection to OAuth2 service.
     *        headers:
     *          Location:
     *            description: URI to OAuth2 token endpoint.
     *            schema:
     *              type: string
     *              format: uri
     *    tags:
     *      - Auth
     */
    router.get('/auth/login/:provider', endpoint(this.login));

    return router;
  }

  private login = async (req: Request, res: Response) => {
    throw new NotImplementedError();
  };
}
