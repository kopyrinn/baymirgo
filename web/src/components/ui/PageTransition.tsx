'use client';

import { useEffect, useState } from 'react';
import { usePathname } from 'next/navigation';

interface PageTransitionProps {
  children: React.ReactNode;
  className?: string;
}

export default function PageTransition({ children, className = '' }: PageTransitionProps) {
  const pathname = usePathname();
  const [isVisible, setIsVisible] = useState(false);
  const [displayChildren, setDisplayChildren] = useState(children);

  useEffect(() => {
    // Start exit animation
    setIsVisible(false);

    // After exit animation, update children and start enter animation
    const timer = setTimeout(() => {
      setDisplayChildren(children);
      setIsVisible(true);
    }, 250); // Half of transition duration

    return () => clearTimeout(timer);
  }, [pathname]); // Remove children dependency

  useEffect(() => {
    // Update children without animation when they change but pathname doesn't
    setDisplayChildren(children);
  }, [children]);

  useEffect(() => {
    // Initial mount animation
    setIsVisible(true);
  }, []);

  return (
    <div
      className={`transition-all duration-500 ease-out ${
        isVisible
          ? 'opacity-100 translate-y-0'
          : 'opacity-0 translate-y-8'
      } ${className}`}
    >
      {displayChildren}
    </div>
  );
}

// Slide transition variant (now slide up from bottom)
export function SlideTransition({ children, className = '' }: PageTransitionProps) {
  const pathname = usePathname();
  const [isVisible, setIsVisible] = useState(false);
  const [displayChildren, setDisplayChildren] = useState(children);

  useEffect(() => {
    setIsVisible(false);

    const timer = setTimeout(() => {
      setDisplayChildren(children);
      setIsVisible(true);
    }, 300);

    return () => clearTimeout(timer);
  }, [pathname]); // Remove children dependency

  useEffect(() => {
    // Update children without animation when they change but pathname doesn't
    setDisplayChildren(children);
  }, [children]);

  useEffect(() => {
    setIsVisible(true);
  }, []);

  return (
    <div
      className={`transition-all duration-600 ease-out ${
        isVisible
          ? 'opacity-100 translate-y-0'
          : 'opacity-0 translate-y-12'
      } ${className}`}
    >
      {displayChildren}
    </div>
  );
}

// Scale transition variant (now slide up + scale)
export function ScaleTransition({ children, className = '' }: PageTransitionProps) {
  const pathname = usePathname();
  const [isVisible, setIsVisible] = useState(false);
  const [displayChildren, setDisplayChildren] = useState(children);

  useEffect(() => {
    setIsVisible(false);

    const timer = setTimeout(() => {
      setDisplayChildren(children);
      setIsVisible(true);
    }, 250);

    return () => clearTimeout(timer);
  }, [pathname]); // Remove children dependency

  useEffect(() => {
    // Update children without animation when they change but pathname doesn't
    setDisplayChildren(children);
  }, [children]);

  useEffect(() => {
    setIsVisible(true);
  }, []);

  return (
    <div
      className={`transition-all duration-500 ease-out ${
        isVisible
          ? 'opacity-100 scale-100 translate-y-0'
          : 'opacity-0 scale-95 translate-y-6'
      } ${className}`}
    >
      {displayChildren}
    </div>
  );
}
