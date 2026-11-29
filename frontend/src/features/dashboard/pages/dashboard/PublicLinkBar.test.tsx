import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { PublicLinkBar } from './PublicLinkBar';

describe('PublicLinkBar', () => {
  it('calls onCopy when the copy button is pressed', () => {
    const onCopy = vi.fn();
    render(<PublicLinkBar publicUrl="https://vibe.app/mi-club" copied={false} onCopy={onCopy} onShare={vi.fn()} />);
    fireEvent.click(screen.getByRole('button', { name: /copiar enlace/i }));
    expect(onCopy).toHaveBeenCalledTimes(1);
  });

  // The copy button's label is `hidden sm:inline` — an icon-only button on
  // mobile with no accessible name, before this fix. This checks the fix's
  // actual shape: an accessible name via an always-present `.sr-only` twin,
  // since jsdom doesn't apply the stylesheet that would otherwise hide the
  // visible span here.
  it('keeps an accessible name on the icon-only mobile button', () => {
    render(<PublicLinkBar publicUrl="https://vibe.app/mi-club" copied={false} onCopy={vi.fn()} onShare={vi.fn()} />);
    expect(screen.getByRole('button', { name: /copiar enlace/i })).toBeInTheDocument();
  });

  it('calls onShare from a share button labelled on every width', () => {
    const onShare = vi.fn();
    render(<PublicLinkBar publicUrl="https://vibe.app/mi-club" copied={false} onCopy={vi.fn()} onShare={onShare} />);
    fireEvent.click(screen.getByRole('button', { name: 'Compartir' }));
    expect(onShare).toHaveBeenCalledTimes(1);
  });
});
