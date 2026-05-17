'use client';

import { useCallback, useEffect, useState } from 'react';

type UseResendCooldownOptions = {
  initialSeconds?: number;
  capSeconds?: number;
  factor?: number;
};

type UseResendCooldown = {
  // Seconds left in the current cooldown; 0 when idle.
  remaining: number;
  // True while remaining > 0. Convenience for disabled / aria-busy gating.
  isCooling: boolean;
  // Start (or restart) the cooldown using the next backoff step. Each call
  // doubles the previous duration, capped at capSeconds.
  trigger: () => void;
};

// Client-side cooldown for "resend"-style buttons. Server still enforces
// the real rate limit (Cognito's LimitExceededException → RATE_LIMITED),
// so this is a UX guard against accidental spam, not a security control.
//
// Cooldown ticks off an endsAt timestamp rather than decrementing a
// counter on every tick — that way a backgrounded tab catches up correctly
// when it comes back into focus instead of pausing the clock.
export const useResendCooldown = ({
  initialSeconds = 30,
  capSeconds = 300,
  factor = 2,
}: UseResendCooldownOptions = {}): UseResendCooldown => {
  const [attempts, setAttempts] = useState(0);
  const [endsAt, setEndsAt] = useState<number | null>(null);
  const [now, setNow] = useState<number>(() => Date.now());

  useEffect(() => {
    if (endsAt === null) return;
    const id = setInterval(() => {
      const n = Date.now();
      setNow(n);
      if (n >= endsAt) {
        setEndsAt(null);
      }
    }, 250);
    return () => clearInterval(id);
  }, [endsAt]);

  const remaining = endsAt
    ? Math.max(0, Math.ceil((endsAt - now) / 1000))
    : 0;

  const trigger = useCallback(() => {
    const seconds = Math.min(initialSeconds * factor ** attempts, capSeconds);
    setAttempts((n) => n + 1);
    const next = Date.now() + seconds * 1000;
    setEndsAt(next);
    setNow(Date.now());
  }, [attempts, initialSeconds, factor, capSeconds]);

  return { remaining, isCooling: remaining > 0, trigger };
};
