'use client';

import { useEffect, useRef } from 'react';
import * as THREE from 'three';
import { twMerge } from 'tailwind-merge';

const OrbHero = ({ className }: { className?: string }) => {
    const box = useRef<HTMLDivElement>(null);
    const canvas = useRef<HTMLCanvasElement>(null);

    useEffect(() => {
        const element = box.current;
        const canvasElement = canvas.current;
        if (!element || !canvasElement) return;

        let renderer: THREE.WebGLRenderer;
        try {
            renderer = new THREE.WebGLRenderer({ canvas: canvasElement, antialias: true, alpha: true });
        } catch {
            element.dataset.fallback = 'true';
            return;
        }

        renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
        const scene = new THREE.Scene();
        const camera = new THREE.PerspectiveCamera(38, 1, 0.1, 100);
        camera.position.z = 6.4;

        const pointCount = 3600;
        const base = new Float32Array(pointCount * 3);
        const positions = new Float32Array(pointCount * 3);
        const colors = new Float32Array(pointCount * 3);
        const ivory = new THREE.Color('#f7f4ef');
        const accents = [new THREE.Color('#d9a441'), new THREE.Color('#e64468'), new THREE.Color('#e66121')];
        for (let index = 0; index < pointCount; index++) {
            const sphereY = 1 - (2 * (index + 0.5)) / pointCount;
            const ringRadius = Math.sqrt(1 - sphereY * sphereY);
            const angle = index * 2.399963;
            const sphereX = Math.cos(angle) * ringRadius;
            const sphereZ = Math.sin(angle) * ringRadius;
            base.set([sphereX, sphereY, sphereZ], index * 3);
            positions.set([sphereX * 1.6, sphereY * 1.6, sphereZ * 1.6], index * 3);
            const color = (index * 7919) % 100 < 12 ? accents[index % 3] : ivory;
            colors.set([color.r, color.g, color.b], index * 3);
        }

        const geometry = new THREE.BufferGeometry();
        geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3));
        geometry.setAttribute('color', new THREE.BufferAttribute(colors, 3));
        const material = new THREE.PointsMaterial({ size: 0.022, vertexColors: true, transparent: true, opacity: 0.9, depthWrite: false });
        const points = new THREE.Points(geometry, material);
        scene.add(points);

        const resize = () => {
            const width = element.clientWidth || 1;
            const height = element.clientHeight || 1;
            renderer.setSize(width, height, false);
            camera.aspect = width / height;
            camera.updateProjectionMatrix();
            renderer.render(scene, camera);
        };

        const resizeObserver = new ResizeObserver(resize);
        resizeObserver.observe(element);
        resize();

        let targetX = 0;
        let targetY = 0;
        const onMove = (event: PointerEvent) => {
            const bounds = element.getBoundingClientRect();
            targetX = ((event.clientX - bounds.left) / bounds.width - 0.5) * 0.6;
            targetY = ((event.clientY - bounds.top) / bounds.height - 0.5) * 0.4;
        };

        const onLeave = () => {
            targetX = 0;
            targetY = 0;
        };

        element.addEventListener('pointermove', onMove);
        element.addEventListener('pointerleave', onLeave);

        let frameRequest = 0;
        const frame = (timestamp: number) => {
            const phase = timestamp * 0.0006;
            for (let index = 0; index < pointCount; index++) {
                const offset = index * 3;
                const wave =
                    Math.sin(base[offset] * 2.6 + phase) * Math.cos(base[offset + 1] * 2.2 + phase * 1.2) * Math.sin(base[offset + 2] * 2.9 + phase * 0.8);
                const radiusScale = 1.6 * (1 + 0.07 * wave);
                positions[offset] = base[offset] * radiusScale;
                positions[offset + 1] = base[offset + 1] * radiusScale;
                positions[offset + 2] = base[offset + 2] * radiusScale;
            }

            geometry.attributes.position.needsUpdate = true;
            points.rotation.y += 0.0018;
            points.rotation.x += (targetY - points.rotation.x) * 0.03;
            points.rotation.z += (-targetX * 0.5 - points.rotation.z) * 0.03;
            renderer.render(scene, camera);
            frameRequest = requestAnimationFrame(frame);
        };

        const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
        const sync = () => {
            cancelAnimationFrame(frameRequest);
            if (reducedMotion.matches) renderer.render(scene, camera);
            else frameRequest = requestAnimationFrame(frame);
        };

        reducedMotion.addEventListener('change', sync);
        sync();

        return () => {
            cancelAnimationFrame(frameRequest);
            reducedMotion.removeEventListener('change', sync);
            element.removeEventListener('pointermove', onMove);
            element.removeEventListener('pointerleave', onLeave);
            resizeObserver.disconnect();
            geometry.dispose();
            material.dispose();
            renderer.dispose();
        };
    }, []);

    return (
        <div ref={box} role="img" aria-label="A 3D particle orb that follows the cursor" className={twMerge('group relative', className)}>
            <canvas ref={canvas} className="block size-full group-data-[fallback=true]:hidden" />
            <div
                aria-hidden
                className="absolute top-1/2 left-1/2 hidden aspect-square h-[64%] -translate-x-1/2 -translate-y-1/2 rounded-full group-data-[fallback=true]:block"
                style={{
                    background:
                        'radial-gradient(circle at 35% 30%, #f7f4ef 0%, rgba(247,244,239,0.35) 18%, transparent 46%), radial-gradient(circle at 70% 70%, rgba(230,68,104,0.55), transparent 55%), radial-gradient(circle at 30% 75%, rgba(217,164,65,0.45), transparent 50%), radial-gradient(circle, rgba(230,97,33,0.25), transparent 70%)',
                    filter: 'blur(2px)',
                }}
            />
        </div>
    );
};

export { OrbHero };
