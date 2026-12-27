import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/react';
import { SkeletonPage } from './Skeletons';

describe('Skeleton pages', () => {
  it('SkeletonPage renders exactly one status role (nested SkeletonTable stays aria-hidden)', () => {
    render(<SkeletonPage />);
    expect(screen.getAllByRole('status')).toHaveLength(1);
  });
});
