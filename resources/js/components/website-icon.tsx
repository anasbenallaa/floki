import { Icon } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { websiteURL } from '@/lib/websites';

/** The website's own icon, or a key when it has none. */
export function WebsiteIcon({ website }: { website: string }) {
    const [loaded, setLoaded] = useState(false);

    return (
        <span className="relative flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-[10px] border border-neutral-200 bg-white">
            {!loaded && <Icon source="key" color="subdued" />}
            <img
                src={new URL('/favicon.ico', websiteURL(website)).href}
                alt=""
                loading="lazy"
                referrerPolicy="no-referrer"
                onLoad={() => setLoaded(true)}
                className={`absolute size-5 object-contain ${loaded ? '' : 'opacity-0'}`}
            />
        </span>
    );
}
