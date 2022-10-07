import { GroupRepository, RoleRepository, UserRepository } from '@/data';
import { IRequestContext } from '@/types';

type Repositories = {
  group: GroupRepository;
  user: UserRepository;
  role: RoleRepository;
};

export type IContext = {
  repositories: Repositories;
} & IRequestContext;
