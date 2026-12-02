import { useEffect, useRef, useState } from "react";
import "./landing-brand-mark.css";

interface LandingBrandMarkProps {
  revealing?: boolean;
  onRevealEnd?: () => void;
}

export function LandingBrandMark({ revealing = false, onRevealEnd }: LandingBrandMarkProps) {
  const logo = useRef<HTMLImageElement>(null);
  const [logoState, setLogoState] = useState<"loading" | "ready" | "unavailable">("loading");

  useEffect(() => {
    const image = logo.current;
    if (!image) return;

    let active = true;
    void image.decode().then(
      () => {
        if (active) setLogoState("ready");
      },
      () => {
        if (active) setLogoState("unavailable");
      },
    );
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (revealing && logoState === "unavailable") onRevealEnd?.();
  }, [logoState, onRevealEnd, revealing]);

  return (
    <div aria-hidden="true" className="landing-brand-mark relative mx-auto size-10">
      <img
        ref={logo}
        src="/favicon.svg"
        alt=""
        width={40}
        height={40}
        className="block size-full"
      />
      {revealing && logoState === "ready" ? (
        <>
          {/* Light overlays aligned to the four panes in favicon.svg. */}
          <svg
            aria-hidden="true"
            className="landing-brand-mark__panes"
            viewBox="0 0 32 32"
            focusable="false"
          >
            <g>
              <rect x="7" y="7" width="8" height="8" rx="1.5" />
            </g>
            <g>
              <rect x="17" y="7" width="8" height="8" rx="1.5" />
            </g>
            <g>
              <rect x="7" y="17" width="8" height="8" rx="1.5" />
            </g>
            <g>
              <rect x="17" y="17" width="8" height="8" rx="1.5" />
            </g>
          </svg>
          <span
            className="landing-brand-mark__glass"
            onAnimationEnd={(event) => {
              if (
                event.target === event.currentTarget &&
                event.animationName === "landing-glass-reveal"
              ) {
                onRevealEnd?.();
              }
            }}
          />
        </>
      ) : null}
    </div>
  );
}
