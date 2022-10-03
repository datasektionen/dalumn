import { Group } from '@prisma/client';

export type IGroup = Group;
export type INewGroup = Omit<IGroup, 'id' | 'createdAt' | 'updatedAt'>;
export type IUpdateGroup = Omit<IGroup, 'id' | 'createdAt' | 'updatedAt'>;
export type IPartialGroup = Pick<IGroup, 'id'> & Partial<IGroup>;

/**
 * @openapi
 * components:
 *   schemas:
 *     Group:
 *       title: Group
 *       type: object
 *       properties:
 *         id:
 *           *idProperty
 *         name:
 *           type: string
 *           description: The name of the group
 *           example: D-17
 *         bio:
 *           type: string
 *           description: A description of the group
 *           example: Folk som började 2017
 *         createdAt:
 *           *createdAtProperty
 *         updatedAt:
 *           *updatedAtProperty
 *       required:
 *         - name
 *         - bio
 */
export interface GroupDto {
  id: string;
  name: string;
  bio: string;
  updatedAt: Date;
  createdAt: Date;
}
