import { GetGroupService } from '@/service';
import { Request, Response, Router } from 'express';
import { endpoint, getContext, okResponse } from '../../utils';

export class GroupController {
  public get routes(): Router {
    const router = Router();

    // TODO: Reference params etc instead
    /**
     * @openapi
     * /groups/{id}:
     *   get:
     *     summary: Get a single group
     *     operationId: getGroup
     *     parameters:
     *       - in: path
     *         name: id
     *         required: true
     *         schema:
     *           type: string
     *           format: uuid
     *     responses:
     *       200:
     *         description: OK
     *     tags:
     *       - Group
     */
    router.get('/groups/:id', endpoint(this.get));

    return router;
  }

  private get = async (req: Request, res: Response) => {
    const { id } = req.params;
    const service = new GetGroupService(getContext());
    const data = await service.get(id);
    return okResponse(res, data);
  };
}
