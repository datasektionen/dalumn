import { PermissionsEnum } from '@/types';
import { RoleMapper } from './role-mapper';

describe('RoleMapper', () => {
  describe('isProperty', () => {
    test('should succeed with valid orderBy key', () => {
      expect(RoleMapper.isProperty('id')).toBe(true);
      expect(RoleMapper.isProperty('name')).toBe(true);
      expect(RoleMapper.isProperty('description')).toBe(true);
      expect(RoleMapper.isProperty('createdAt')).toBe(true);
      expect(RoleMapper.isProperty('updatedAt')).toBe(true);
      expect(RoleMapper.isProperty('permissions')).toBe(true);
    });

    test('should fail with invalid orderBy key', () => {
      expect(RoleMapper.isProperty('a')).toBe(false);
      expect(RoleMapper.isProperty('adawd')).toBe(false);
      expect(RoleMapper.isProperty('userId')).toBe(false);
    });
  });

  describe('preProcess', () => {
    test('should trim name', () => {
      expect(
        RoleMapper.preProcess({ name: '    Axel       Elmarsson     \n\n  \r', description: '', permissions: [] }).name
      ).toBe('Axel       Elmarsson');
    });

    test('should trim description', () => {
      expect(
        RoleMapper.preProcess({ name: '', description: ' Hello  there   \r\n', permissions: [] }).description
      ).toBe('Hello  there');
    });

    test('should remove invalid permissions', () => {
      expect(
        RoleMapper.preProcess({ name: '', description: '', permissions: ['a', 'b', 'c'] }).permissions
      ).toStrictEqual([]);
    });

    test('should remove duplicates', () => {
      expect(
        RoleMapper.preProcess({
          name: '',
          description: '',
          permissions: [PermissionsEnum.GroupCreate, PermissionsEnum.GroupCreate],
        }).permissions
      ).toStrictEqual([PermissionsEnum.GroupCreate]);
    });

    test('should keep permissions', () => {
      expect(
        RoleMapper.preProcess({
          name: '',
          description: '',
          permissions: [PermissionsEnum.GroupCreate, PermissionsEnum.RoleCreate],
        }).permissions
      ).toStrictEqual([PermissionsEnum.GroupCreate, PermissionsEnum.RoleCreate]);
    });
  });
});
