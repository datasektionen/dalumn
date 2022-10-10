import { getContext, noContentResponse, okResponse, paginatedResponse, protectedEndpoint } from '@/api/utils';
import { getPaginationOptions } from '@/api/utils/pagination-helper';
import {
  CreateRoleService,
  DeleteRoleService,
  GetPermissionsService,
  GetRoleService,
  UpdateRoleService,
} from '@/service';
import { IRole } from '@/types';
import { Request, Response, Router } from 'express';
import { RoleMapper } from './role-mapper';

export class RoleController {
  public get routes() {
    const router = Router();

    /**
     * @openapi
     * /roles/permissions:
     *   get:
     *     summary: Get all permissions
     *     operationId: getPermissions
     *     security:
     *       - cookieAuth: []
     *     responses:
     *       200:
     *         description: The request was successful.
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *     tags:
     *       - Roles
     */
    router.get('/roles/permissions', protectedEndpoint(this.getPermissions));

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
     *         content: *rolesContent
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *     tags:
     *       - Roles
     */
    router.get('/roles', protectedEndpoint(this.getRoles));

    /**
     * @openapi
     * /roles:
     *   post:
     *     summary: Create a role
     *     operationId: createRole
     *     security:
     *       - cookieAuth: []
     *     requestBody:
     *       required: true
     *       content: *roleContent
     *     responses:
     *       200:
     *         description: The request was successful.
     *         content: *idObject
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *       409: *conflictResponse
     *     tags:
     *       - Roles
     */
    router.post('/roles', protectedEndpoint(this.createRole, 'roles.create'));

    /**
     * @openapi
     * /roles/{id}:
     *   put:
     *     summary: Update a role
     *     operationId: updateRole
     *     security:
     *       - cookieAuth: []
     *     parameters:
     *       - *idPathParam
     *     requestBody:
     *       required: true
     *       content: *roleContent
     *     responses:
     *       204: *noContentResponse
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *       404: *notFoundResponse
     *       409: *conflictResponse
     *     tags:
     *       - Roles
     */
    router.put('/roles/:id', protectedEndpoint(this.putUpdateRole, 'roles.update'));

    /**
     * @openapi
     * /roles/{id}:
     *   patch:
     *     summary: Update a role (partially)
     *     operationId: updatePartiallyRole
     *     security:
     *       - cookieAuth: []
     *     parameters:
     *       - *idPathParam
     *     requestBody:
     *       required: true
     *       content: *partialRoleContent
     *     responses:
     *       204: *noContentResponse
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *       404: *notFoundResponse
     *       409: *conflictResponse
     *     tags:
     *       - Roles
     */
    router.patch('/roles/:id', protectedEndpoint(this.patchUpdateRole, 'roles.update'));

    /**
     * @openapi
     * /roles/{id}:
     *   delete:
     *     summary: Delete a role
     *     operationId: deleteRole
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
     *       - Roles
     */
    router.delete('/roles/:id', protectedEndpoint(this.deleteRole, 'roles.delete'));

    return router;
  }

  private getRoles = async (req: Request, res: Response) => {
    const pagination = getPaginationOptions<IRole>(req, RoleMapper.isProperty);
    const service = new GetRoleService(getContext());
    const data = await service.getMany(pagination);
    return paginatedResponse<IRole>(res, '/roles', data, RoleMapper.toRoleDto);
  };

  private createRole = async (req: Request, res: Response) => {
    const data = req.body;
    const service = new CreateRoleService(getContext());
    const input = RoleMapper.preProcess(data);
    const result = await service.create(input);
    return okResponse(res, { id: result.id });
  };

  private putUpdateRole = async (req: Request, res: Response) => {
    const data = req.body;
    const { id } = req.params;
    const service = new UpdateRoleService(getContext());
    const input = RoleMapper.preProcess(data);
    await service.update(id, input);
    return noContentResponse(res);
  };

  private patchUpdateRole = async (req: Request, res: Response) => {
    const { name, description, permissions } = req.body;
    const { id } = req.params;
    const service = new UpdateRoleService(getContext());
    const input = RoleMapper.partialPreProcess({
      name,
      description,
      permissions,
    });
    await service.patch(id, input);
    return noContentResponse(res);
  };

  private deleteRole = async (req: Request, res: Response) => {
    const { id } = req.params;
    const service = new DeleteRoleService(getContext());
    await service.delete(id);
    return noContentResponse(res);
  };

  private getPermissions = async (req: Request, res: Response) => {
    const service = new GetPermissionsService(getContext());
    const data = await service.getAll();
    return okResponse(res, data);
  };
}
