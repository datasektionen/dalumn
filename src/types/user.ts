import { User } from '@prisma/client';

export type IUser = User;
export type INewUser = Omit<IUser, 'id' | 'createdAt' | 'updatedAt' | 'verified' | 'banned'>;
export type IUpdateUser = Omit<IUser, 'id' | 'createdAt' | 'updatedAt' | 'verified' | 'banned'>;
export type IPartialUser = Pick<IUser, 'id'> & Partial<IUser>;

/**
 * @openapi
 * components:
 *   schemas:
 *     User:
 *       title: User
 *       type: object
 *       properties:
 *         id:
 *           *idProperty
 *         name:
 *           type: string
 *           description: The name of the user
 *           example: Axel Elmarsson
 *         email:
 *           type: string
 *           format: email
 *         image:
 *           type: string
 *           description: URL to user's image
 *         verified:
 *           type: boolean
 *           readOnly: true
 *         roleId:
 *           type: string
 *           format: uuid
 *           readOnly: true
 *         banned:
 *           type: boolean
 *           readOnly: true
 *         createdAt:
 *           *createdAtProperty
 *         updatedAt:
 *           *updatedAtProperty
 *       required:
 *         - name
 *         - bio
 */
export interface UserDto {
  id: string;
  name: string;
  image: string;
  email: string;
  updatedAt: Date;
  createdAt: Date;
  verified: boolean;
  banned: boolean;
  roleId: string | null;
}
