import { endpoint, getContext, paginatedResponse } from '@/api/utils';
import { getPaginationOptions } from '@/api/utils/pagination-helper';
import { GetRoleService } from '@/service';
import { IRole } from '@/types';
import { Request, Response, Router } from 'express';
import { RoleMapper } from './role-mapper';

export class RoleController {
  public get routes() {
    const router = Router();

    /**
     * @openapi
     * /roles:
     *   get:
     *     summary: Get a list of roles
     *     operationId: getRoles
     *     security:
     *       - cookieAuth: []
     *     parameters:
     *       - *skipQueryParam
     *       - *takeQueryParam
     *       - *orderByQueryParam
     *     responses:
     *       200:
     *         description: The request was successful.
     *         content: *groupsContent
     *       400: *badRequestResponse
     *       403: *forbiddenResponse
     *       401: *unauthorizedResponse
     *     tags:
     *       - Roles
     */
    router.get('/roles', endpoint(this.getRoles));

    return router;
  }

  private getRoles = async (req: Request, res: Response) => {
    const pagination = getPaginationOptions<IRole>(req, RoleMapper.isProperty);
    const service = new GetRoleService(getContext());
    const data = await service.getMany(pagination);
    return paginatedResponse<IRole>(res, '/roles', data, RoleMapper.toRoleDto);
  };
}
