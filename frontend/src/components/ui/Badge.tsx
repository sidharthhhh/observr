/**
 * Badge Component - For status and tags
 */

import * as React from 'react';

interface BadgeProps extends React.HTMLAttributes<HTMLDivElement> {
    variant?: 'default' | 'success' | 'warning' | 'error' | 'secondary';
}

const badgeVariants = {
    default: 'bg-primary text-primary-foreground',
    success: 'bg-green-500 text-white',
    warning: 'bg-yellow-500 text-white',
    error: 'bg-red-500 text-white',
    secondary: 'bg-secondary text-secondary-foreground',
};

export function Badge({
    className = '',
    variant = 'default',
    children,
    ...props
}: BadgeProps) {
    const variantClasses = badgeVariants[variant];

    return (
        <div
            className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold transition-colors ${variantClasses} ${className}`}
            {...props}
        >
            {children}
        </div>
    );
}
