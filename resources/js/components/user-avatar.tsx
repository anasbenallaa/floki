import { Avatar } from '@xco-agency/corex-ui';
import type { ComponentProps } from 'react';

import { initials } from '@/lib/initials';
import type { User } from '@/types';

interface Props {
    user: User;
    size: ComponentProps<typeof Avatar>['size'];
}

export function UserAvatar({ user, size }: Props) {
    return (
        <Avatar
            name={user.name}
            initials={initials(user.name)}
            src={user.avatar_path ? `/${user.avatar_path}` : undefined}
            size={size}
        />
    );
}
