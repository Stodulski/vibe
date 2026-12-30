import { useLayoutEffect, useRef, type ReactNode } from 'react';

const ENTER_CLASS = 'animate-fade-in-scale';

/**
 * The body of a wizard step, fading in when the step changes. The animation is
 * restarted on the same node, not by keying it: a remount would drop the focus
 * that stays on the "next" button between steps.
 */
export function StepPanel({ step, className, children }: { step: number; className: string; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  const shownStep = useRef(step);

  useLayoutEffect(() => {
    const node = ref.current;
    if (!node || shownStep.current === step) return;
    shownStep.current = step;
    node.classList.remove(ENTER_CLASS);
    // Reading layout between the two is what makes the browser start over.
    node.getBoundingClientRect();
    node.classList.add(ENTER_CLASS);
  }, [step]);

  return (
    <div ref={ref} className={className}>
      {children}
    </div>
  );
}
