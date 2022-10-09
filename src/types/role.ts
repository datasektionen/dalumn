import { Role } from '@prisma/client';

export type IRole = Role;
export type INewRole = Omit<IRole, 'id' | 'createdAt' | 'updatedAt'>;
export type IUpdateRole = Omit<IRole, 'id' | 'createdAt' | 'updatedAt'>;
export type IPartialUpdateRole = Partial<Omit<IRole, 'id' | 'createdAt' | 'updatedAt'>>;
export type IPartialRole = Pick<IRole, 'id'> & Partial<IRole>;

/**
 * @openapi
 * components:
 *   schemas:
 *     PartialRole:
 *       title: PartialRole
 *       type: object
 *       properties:
 *         id:
 *           *idProperty
 *         name:
 *           type: string
 *           description: The name of the role
 *           example: Admin
 *         permissions:
 *           type: array
 *           uniqueItems: true
 *           minItems: 1
 *           items:
 *             type: string
 *         description:
 *           type: string
 *           description: A description of the role
 *           example: Can do most actions
 *         createdAt:
 *           *createdAtProperty
 *         updatedAt:
 *           *updatedAtProperty
 */
/**
 * @openapi
 * components:
 *   schemas:
 *     Role:
 *       title: Role
 *       type: object
 *       properties:
 *         id:
 *           *idProperty
 *         name:
 *           type: string
 *           description: The name of the role
 *           example: Admin
 *         permissions:
 *           type: array
 *           uniqueItems: true
 *           minItems: 1
 *           items:
 *             type: string
 *         description:
 *           type: string
 *           description: A description of the role
 *           example: Can do most actions
 *         createdAt:
 *           *createdAtProperty
 *         updatedAt:
 *           *updatedAtProperty
 *       required:
 *         - name
 *         - description
 *         - permissions
 */
export interface RoleDto {
  id: string;
  name: string;
  description: string;
  permissions: string[];
  updatedAt: Date;
  createdAt: Date;
}
