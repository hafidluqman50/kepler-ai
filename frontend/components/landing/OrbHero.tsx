"use client";

import { useEffect, useRef } from "react";
import * as THREE from "three";

/**
 * Breathing particle orb for the landing hero. Ivory points with a few
 * gold / pink / orange ones (Suno's aura colours), tilting toward the pointer.
 * Under prefers-reduced-motion it renders one still frame. Without WebGL
 * (disabled, blocked, or no GPU) it shows a static CSS orb instead.
 */
export function OrbHero({ className }: { className?: string }) {
  const box = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const el = box.current;
    const cv = canvas.current;
    if (!el || !cv) return;

    let renderer: THREE.WebGLRenderer;
    try {
      renderer = new THREE.WebGLRenderer({ canvas: cv, antialias: true, alpha: true });
    } catch {
      el.dataset.fallback = "true";
      return;
    }
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    const scene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(38, 1, 0.1, 100);
    camera.position.z = 6.4;

    const N = 3600;
    const base = new Float32Array(N * 3);
    const pos = new Float32Array(N * 3);
    const col = new Float32Array(N * 3);
    const ivory = new THREE.Color("#f7f4ef");
    const accents = [new THREE.Color("#d9a441"), new THREE.Color("#e64468"), new THREE.Color("#e66121")];
    for (let i = 0; i < N; i++) {
      const y = 1 - (2 * (i + 0.5)) / N;
      const r = Math.sqrt(1 - y * y);
      const th = i * 2.399963;
      const x = Math.cos(th) * r;
      const z = Math.sin(th) * r;
      base.set([x, y, z], i * 3);
      pos.set([x * 1.6, y * 1.6, z * 1.6], i * 3);
      const c = (i * 7919) % 100 < 12 ? accents[i % 3] : ivory;
      col.set([c.r, c.g, c.b], i * 3);
    }
    const geo = new THREE.BufferGeometry();
    geo.setAttribute("position", new THREE.BufferAttribute(pos, 3));
    geo.setAttribute("color", new THREE.BufferAttribute(col, 3));
    const mat = new THREE.PointsMaterial({ size: 0.022, vertexColors: true, transparent: true, opacity: 0.9, depthWrite: false });
    const points = new THREE.Points(geo, mat);
    scene.add(points);

    const resize = () => {
      const w = el.clientWidth || 1;
      const h = el.clientHeight || 1;
      renderer.setSize(w, h, false);
      camera.aspect = w / h;
      camera.updateProjectionMatrix();
      renderer.render(scene, camera);
    };
    const ro = new ResizeObserver(resize);
    ro.observe(el);
    resize();

    let tx = 0;
    let ty = 0;
    const onMove = (e: PointerEvent) => {
      const b = el.getBoundingClientRect();
      tx = ((e.clientX - b.left) / b.width - 0.5) * 0.6;
      ty = ((e.clientY - b.top) / b.height - 0.5) * 0.4;
    };
    const onLeave = () => {
      tx = 0;
      ty = 0;
    };
    el.addEventListener("pointermove", onMove);
    el.addEventListener("pointerleave", onLeave);

    let raf = 0;
    const frame = (t: number) => {
      const s = t * 0.0006;
      for (let i = 0; i < N; i++) {
        const k = i * 3;
        const n = Math.sin(base[k] * 2.6 + s) * Math.cos(base[k + 1] * 2.2 + s * 1.2) * Math.sin(base[k + 2] * 2.9 + s * 0.8);
        const m = 1.6 * (1 + 0.07 * n);
        pos[k] = base[k] * m;
        pos[k + 1] = base[k + 1] * m;
        pos[k + 2] = base[k + 2] * m;
      }
      geo.attributes.position.needsUpdate = true;
      points.rotation.y += 0.0018;
      points.rotation.x += (ty - points.rotation.x) * 0.03;
      points.rotation.z += (-tx * 0.5 - points.rotation.z) * 0.03;
      renderer.render(scene, camera);
      raf = requestAnimationFrame(frame);
    };

    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const sync = () => {
      cancelAnimationFrame(raf);
      if (mq.matches) renderer.render(scene, camera);
      else raf = requestAnimationFrame(frame);
    };
    mq.addEventListener("change", sync);
    sync();

    return () => {
      cancelAnimationFrame(raf);
      mq.removeEventListener("change", sync);
      el.removeEventListener("pointermove", onMove);
      el.removeEventListener("pointerleave", onLeave);
      ro.disconnect();
      geo.dispose();
      mat.dispose();
      renderer.dispose();
    };
  }, []);

  return (
    <div ref={box} role="img" aria-label="Orb partikel 3D yang bergerak mengikuti kursor" className={`group relative ${className ?? ""}`}>
      <canvas ref={canvas} className="block size-full group-data-[fallback=true]:hidden" />
      <div
        aria-hidden
        className="absolute top-1/2 left-1/2 hidden aspect-square h-[64%] -translate-x-1/2 -translate-y-1/2 rounded-full group-data-[fallback=true]:block"
        style={{
          background:
            "radial-gradient(circle at 35% 30%, #f7f4ef 0%, rgba(247,244,239,0.35) 18%, transparent 46%), radial-gradient(circle at 70% 70%, rgba(230,68,104,0.55), transparent 55%), radial-gradient(circle at 30% 75%, rgba(217,164,65,0.45), transparent 50%), radial-gradient(circle, rgba(230,97,33,0.25), transparent 70%)",
          filter: "blur(2px)",
        }}
      />
    </div>
  );
}
