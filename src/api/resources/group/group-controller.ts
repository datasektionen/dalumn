import { NotImplementedError } from '@/common';
import { GetGroupService } from '@/service';
import { Group } from '@prisma/client';
import { Request, Response, Router } from 'express';
import { endpoint, getContext, okResponse, paginatedResponse } from '../../utils';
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
     *     parameters:
     *       - *idPathParam
     *     responses:
     *       200:
     *         description: The request was successful.
     *         content: *groupContent
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *       404: *notFoundResponse
     *     tags:
     *       - Group
     */
    router.get('/groups/:id', endpoint(this.get));

    /**
     * @openapi
     * /groups:
     *   get:
     *     summary: Get a list of groups
     *     operationId: getGroups
     *     parameters:
     *       - *skipQueryParam
     *       - *takeQueryParam
     *       - *orderByQueryParam
     *     responses:
     *       200:
     *         description: The request was successful.
     *         content: *groupsContent
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *     tags:
     *       - Group
     */
    router.get('/groups', endpoint(this.getMany));

    /**
     * @openapi
     * /groups/search:
     *   post:
     *     summary: Search for a group
     *     operationId: searchGroups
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
     *       200:
     *         description: The request was successful.
     *         content: *groupsContent
     *       400: *badRequestResponse
     *       401: *unauthorizedResponse
     *     tags:
     *       - Group
     */
    router.post('/groups/search', endpoint(this.search));

    return router;
  }

  private getMany = async (req: Request, res: Response) => {
    const pagination = getPaginationOptions<Group>(req, GroupMapper.isProperty);

    const service = new GetGroupService(getContext());
    const data = await service.getMany(pagination);

    return paginatedResponse<Group>(res, '/groups', data, GroupMapper.toGroupDto);
  };

  private get = async (req: Request, res: Response) => {
    const { id } = req.params;
    const service = new GetGroupService(getContext());

    const data = await service.getById(id);
    return okResponse(res, data);
  };

  private search = async (req: Request, res: Response) => {
    // TODO: Elasticsearch
    throw new NotImplementedError();
  };
}
