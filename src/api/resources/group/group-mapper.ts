import { GroupDto, IGroup, INewGroup, IUpdateGroup } from '@/types';
import { isObjectKey } from '@/utils';

export class GroupMapper {
  public static toGroupDto(group: IGroup): GroupDto {
    return {
      id: group.id,
      name: group.name,
      bio: group.bio,
      createdAt: group.createdAt,
      updatedAt: group.updatedAt,
    };
  }

  // Used by isProperty. Represents all valid keys of the entity.
  private static newGroup(): IGroup {
    return {
      id: '',
      name: '',
      bio: '',
      createdAt: new Date(),
      updatedAt: new Date(),
    };
  }

  public static preProcess({ bio, name }: INewGroup | IUpdateGroup): INewGroup | IUpdateGroup {
    return {
      bio: bio.trim(),
      name: name.trim(),
    };
  }

  // Used to validate orderBy keys
  public static isProperty(property: string): boolean {
    return isObjectKey(property, GroupMapper.newGroup());
  }
}
