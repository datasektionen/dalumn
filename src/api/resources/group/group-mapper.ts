import { GroupDto, IGroup } from '@/types';

interface Test {
  a: string;
}

export class GroupMapper {
  // TODO

  public static toGroupDto(group: IGroup): GroupDto {
    return {
      id: group.id,
      name: group.name,
      bio: group.bio,
      createdAt: group.createdAt,
      updatedAt: group.updatedAt,
    };
  }

  public static toGroup(groupDto: GroupDto): IGroup {
    return {
      id: groupDto.id,
      name: groupDto.name,
      bio: groupDto.bio,
      createdAt: groupDto.createdAt,
      updatedAt: groupDto.updatedAt,
    };
  }

  // https://stackoverflow.com/a/11040508
  public static isProperty(property: string) {
    const a = GroupMapper.toGroup({} as GroupDto);
    return !!a.hasOwnProperty(property);
  }
}
