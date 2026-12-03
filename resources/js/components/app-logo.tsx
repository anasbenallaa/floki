import type { SVGAttributes } from 'react';

export function AppLogo(props: SVGAttributes<SVGElement>) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={3}
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden
            xmlns="http://www.w3.org/2000/svg"
            {...props}
        >
            <path d="M7 2.5v19M7 10.5 14 3.5M7 16.5 18 5.5" />
        </svg>
    );
}
