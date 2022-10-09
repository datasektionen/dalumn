import { NotImplementedError } from '@/common';
import { CreateGroupService, GetGroupService, UpdateGroupService } from '@/service';
import { IGroup } from '@/types';
import { Request, Response, Router } from 'express';
import {
  createdResponse,
  getContext,
  noContentResponse,
  okResponse,
  paginatedResponse,
  protectedEndpoint,
} from '../../utils';
import { getPaginationOptions } from '../../utils/pagination-helper';
import { GroupMapper } from './group-mapper';

export class GroupController {
  public get routes(): Router {
    const router = Router();

    /**
     * @openapi
     * /groups/{id}:
     *   get:
     *     summary: Get a single group
     *     operationId: getGroup
     *     security:
     *       - cookieAuth: []
     *     parameters:
     *       - *idPathParam
     *     responses:
     *       200:
     *         description: The request was successful.
     *         content: *groupContent
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *       404: *notFoundResponse
     *     tags:
     *       - Groups
     */
    router.get('/groups/:id', protectedEndpoint(this.get));

    /**
     * @openapi
     * /groups:
     *   get:
     *     summary: Get a list of groups
     *     operationId: getGroups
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
     *       - Groups
     */
    router.get('/groups', protectedEndpoint(this.getMany));

    /**
     * @openapi
     * /groups:
     *   post:
     *     summary: Create a group
     *     operationId: createGroup
     *     security:
     *       - cookieAuth: []
     *     requestBody:
     *       required: true
     *       content: *groupContent
     *     responses:
     *       201:
     *         description: The request was successful.
     *         content: *idObject
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *       409: *conflictResponse
     *     tags:
     *       - Groups
     */
    router.post('/groups', protectedEndpoint(this.create, 'group.create'));

    /**
     * @openapi
     * /groups/{id}:
     *   put:
     *     summary: Update a group
     *     operationId: updateGroups
     *     security:
     *       - cookieAuth: []
     *     parameters:
     *       - *idPathParam
     *     requestBody:
     *       required: true
     *       content: *groupContent
     *     responses:
     *       204: *noContentResponse
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       403: *forbiddenResponse
     *       409: *conflictResponse
     *     tags:
     *       - Groups
     */
    router.put('/groups/:id', protectedEndpoint(this.update, 'group.update'));

    /**
     * @openapi
     * /groups/search:
     *   post:
     *     summary: Search for a group
     *     operationId: searchGroups
     *     security:
     *       - cookieAuth: []
     *     requestBody:
     *       required: true
     *       content:
     *         application/json:
     *           schema:
     *             type: object
     *             properties:
     *               query:
     *                 type: string
     *     parameters:
     *       - *skipQueryParam
     *       - *takeQueryParam
     *       - *orderByQueryParam
     *     responses:
     *       501: *notImplementedResponse
     *     tags:
     *       - Groups
     */
    router.post('/groups/search', protectedEndpoint(this.search));

    return router;
  }

  private getMany = async (req: Request, res: Response) => {
    const pagination = getPaginationOptions<IGroup>(req, GroupMapper.isProperty);

    const service = new GetGroupService(getContext());
    const data = await service.getMany(pagination);

    return paginatedResponse<IGroup>(res, '/groups', data, GroupMapper.toGroupDto);
  };

  private get = async (req: Request, res: Response) => {
    const { id } = req.params;
    const service = new GetGroupService(getContext());

    const data = await service.getById(id);
    const dto = GroupMapper.toGroupDto(data);
    return okResponse(res, dto);
  };

  private create = async (req: Request, res: Response) => {
    const payload = req.body;
    const service = new CreateGroupService(getContext());

    const input = GroupMapper.preProcess(payload);
    const data = await service.create(input);

    return createdResponse(res, data);
  };

  private update = async (req: Request, res: Response) => {
    const payload = req.body;
    const { id } = req.params;
    const service = new UpdateGroupService(getContext());

    const input = GroupMapper.preProcess(payload);
    await service.update(id, input);

    return noContentResponse(res);
  };

  private search = async (req: Request, res: Response) => {
    // TODO: Elasticsearch
    throw new NotImplementedError();
  };
}
