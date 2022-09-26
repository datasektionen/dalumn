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
 *       required:
 *         - name
 *         - bio
 */
export interface GroupDto {
  id: string;
  name: string;
  bio: string;
}
