import { BadRequestError } from '@/common';
import { ALL_PERMISSIONS } from '@/types';

export const checkAtLeastOnePermissionProvided = (permissions: string[]) => {
  if (permissions.length === 0) {
    const legal = ALL_PERMISSIONS.map((p) => `"${p}"`).join(', ');
    throw new BadRequestError(`Invalid permissions provided. Legal permissions: ${legal}.`);
  }
};
