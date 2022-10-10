import { GroupMapper } from './group-mapper';

describe('GroupMapper', () => {
  describe('isProperty', () => {
    test('should succeed with valid orderBy key', () => {
      expect(GroupMapper.isProperty('id')).toBe(true);
      expect(GroupMapper.isProperty('name')).toBe(true);
      expect(GroupMapper.isProperty('bio')).toBe(true);
      expect(GroupMapper.isProperty('createdAt')).toBe(true);
      expect(GroupMapper.isProperty('updatedAt')).toBe(true);
    });

    test('should fail with invalid orderBy key', () => {
      expect(GroupMapper.isProperty('a')).toBe(false);
      expect(GroupMapper.isProperty('adawd')).toBe(false);
      expect(GroupMapper.isProperty('userId')).toBe(false);
    });
  });

  describe('preProcess', () => {
    test('should trim name', () => {
      expect(GroupMapper.preProcess({ name: '    Axel       Elmarsson     \n\n    ', bio: '' }).name).toBe(
        'Axel       Elmarsson'
      );
    });

    test('should trim bio', () => {
      expect(GroupMapper.preProcess({ bio: ' Hej  på dig   ', name: '' }).bio).toBe('Hej  på dig');
    });
  });
});
