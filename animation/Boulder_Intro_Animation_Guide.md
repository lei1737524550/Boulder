### Boulder — Ink Erosion Transition Design Guide

Implementation Baseline: V12 (Passed User Visual Acceptance) Use Cases: Launcher entrance animations and full-screen transitions before game launch.

### 01\. Design Objectives

Use a continuously bouncing and rotating pixel-art boulder as the visual centerpiece, transitioning from a light background to a completely black screen through noise-based generation and dark erosion.

The animation should feel like a continuous visual process rather than a mechanical sequence of independent effects. Darkness first consumes the surrounding space, then conforms to the boulder's actual silhouette, and finally removes the boulder by reversing its generation animation.

* Preserve the original pixel-art assets without altering the boulder's appearance.

* Maintain visual minimalism without titles, halos, additional particles, or decorative elements.

* Prioritize mobile rendering performance, silhouette accuracy, and seamless transitions.

* Ensure the final frame is completely black, without white outlines, shadows, or residual artifacts.

### 02\. Standard Timeline

| Phase               | Time Interval | Duration | Visual Behavior                                                                                 |
| ------------------- | ------------- | -------- | ----------------------------------------------------------------------------------------------- |
| Generation          | 0–350 ms      | 350 ms   | Reveal the boulder from a blank canvas using an irregular noise-based mask.                     |
| Continuous Motion   | 350–850 ms    | 500 ms   | The boulder continuously bounces and rotates while the background remains unchanged.            |
| Ink Contraction     | 850–1100 ms   | 250 ms   | Darkness advances from the screen perimeter toward the boulder's actual pixel silhouette.       |
| Reverse Dissolution | 1100–1450 ms  | 350 ms   | Reverse the generation mask against a black background until the boulder disappears completely. |

Total duration: 1450 ms.

No additional waiting periods are inserted between phases.

### 03\. Boulder Motion and Generation

The original implementation uses eight embedded PNG boulder assets, with one randomly selected for each playback.

| Parameter          | V12 Baseline                                         |
| ------------------ | ---------------------------------------------------- |
| Display Size       | 96 CSS px, reduced according to viewport constraints |
| Bounce Period      | 400 ms                                               |
| Rotation per Cycle | 96°                                                  |
| Background Color   | #F9FAF5                                              |
| Erosion Color      | #000000                                              |

Bouncing is driven by a periodic function, while rotation uses a continuously accumulated angle. Generation, continuous motion, ink contraction, and reverse dissolution share the same time reference. The motion phase must never reset at phase boundaries.

The generation effect uses a visibility mask derived from spatial coordinates and multi-layer noise rather than applying uniform opacity to the entire sprite.

The final phase reverses the same generation mask, not the direction of the bouncing or rotation.

### 04\. Core Mechanism: Actual Pixel Silhouette

The boulder's boundary is defined by the actual silhouette formed by the outermost non-transparent pixels of its PNG image, rather than its rectangular image bounds, circumscribed circle, or estimated radius.

Implementation procedure:

* Read the PNG alpha channel and extract the contour of its non-transparent pixels.

* Precompute outward-offset contour paths at multiple distances to construct a progressively shrinking erosion aperture.

* Interpolate between precomputed contours during contraction and apply continuous irregular edge perturbations.

* Transform the aperture according to the boulder's current position, bounce, rotation, and scale.

* Gradually reduce noise perturbation as the aperture approaches the boulder, allowing precise alignment with its actual silhouette.

* At the contraction endpoint, erode inward by 1 CSS px along the actual silhouette to eliminate potential white outlines caused by antialiasing and transparent edge pixels.

Key Design Parameter: Silhouette Offset = −1 CSS px.

This pixel refers to a CSS layout pixel, not a source PNG pixel or a physical device pixel. The actual rendering offset must account for the sprite's display scale.

V12 achieves inward coverage by drawing a centered black stroke along the original contour, using the following stroke width in source-image coordinates:

```text
Stroke Width = 2 / f
```

Where `f` is the scaling factor between the displayed sprite and its source image.

This one-pixel overlap is more reliable than exact zero-gap alignment or an outward margin. Slightly consuming the outermost colored pixels prevents the boulder from being surrounded by a visible bright outline.

### 05\. Continuous Contraction and Reverse Transition

The ink contraction phase uses a single progress variable `p` ranging from 0 to 1. It must not be divided into independently eased phases such as contraction toward a circular region followed by background filling.

The V12 contour-distance function is:

```text
q = 1 - p
D = -1 + (R + 1) × q × (0.38 + 0.62 × q)
```

Where:

* `R` is the initial outward-offset distance required to cover the viewport, measured in CSS pixels.

* `D` is the current silhouette offset.

* `p` is the normalized contraction progress.

* `q` is the remaining contraction progress.

The function advances continuously inward throughout the contraction interval. Its velocity does not reach zero at the endpoint, preventing an independent pause before dissolution.

During the final 350 ms, maintain a completely black background and render the boulder using the reversed generation-mask progress, `1 - p`.

Retain the 1 CSS px inward black stroke and stop rendering the shadow. Removed pixels must reveal the black background rather than the original light background.

Do not use a final full-screen opacity fade to conceal residual silhouette artifacts.

At the end of the animation, explicitly clear the entire canvas to pure black to guarantee a deterministic final state.

### 06\. Mobile Performance Strategy

Transfer computational costs from playback to asset preparation.

* Pre-bake a 43-frame generation-mask atlas for each boulder. Reuse the same atlas in reverse for dissolution.

* Precompute alpha contours and multiple outward-offset paths. During playback, perform only lightweight interpolation and path filling.

* Cache shadow textures instead of applying real-time blur filters every frame.

* Use a single visible Canvas to avoid repeated full-screen intermediate-buffer composition.

* Prohibit per-pixel read/write operations such as `getImageData` and `putImageData` during playback.

* Begin animation timing only after asset decoding is complete.

* Drive animation using timestamps provided by `requestAnimationFrame`.

* Limit the rendering device pixel ratio (DPR) to 1.5 in V12. Clear the entire physical pixel buffer to prevent bright screen-edge artifacts at fractional DPR values.

* Stop requesting frames when the animation ends.

* Cancel the previous animation loop before replaying to prevent concurrent rendering loops.

Precomputed atlases increase resource size and initial decoding costs. When integrating the animation into a launcher, use an appropriate asset-preloading strategy instead of generating masks during playback.

### 07\. Reference Rendering Pipeline

```text
Prepare Assets
    ↓
Decode Sprite Atlases
    ↓
Construct Silhouette Paths
    ↓
Start Unified Animation Clock

For each frame:

    Calculate the boulder's position,
    bounce displacement, and rotation.

    If in the generation phase:
        Render the light background.
        Render the forward generation atlas.

    If in the continuous motion phase:
        Render the light background.
        Render the complete boulder.

    If in the ink contraction phase:
        Clear the canvas to black.
        Render the erosion aperture using
        the boulder's current transformation.
        Render the boulder and its shadow.
        Apply inward edge erosion where required.

    If in the reverse dissolution phase:
        Clear the canvas to black.
        Render the reversed generation atlas.
        Apply the 1px inward black stroke.

    If the animation has reached its endpoint:
        Clear the entire canvas to pure black.
        Stop the animation loop.
```

### 08\. Acceptance Checklist

* Total duration strictly follows the 350 + 500 + 250 + 350 ms timeline.

* All eight boulder assets generate, move, and dissolve correctly.

* The boulder maintains continuous motion during generation and dissolution.

* Ink boundaries exhibit irregular, fluid-like contours without proportional rectangular contraction.

* No additional waiting periods or intermediate pauses occur during the 250 ms contraction phase.

* At the contraction endpoint, the ink boundary conforms to the actual non-transparent pixel silhouette of the boulder's current pose, with 1 CSS px of inward coverage.

* No white outlines reappear during reverse dissolution, and no residual shadows remain.

* Every canvas pixel in the final frame equals RGB(0, 0, 0).

* No bright canvas-edge artifacts appear across different viewport sizes and DPR values.

* Initial playback and repeated playback on mobile devices exhibit no noticeable stuttering.

* No continuous rendering overhead remains after the animation finishes.

V12 has passed user visual acceptance. Existing desktop Chromium test records verify the elimination of white outlines across all eight assets at the silhouette-contact frame and sampled reverse-dissolution frames, as well as a completely black final frame.

Quantitative mobile frame-rate measurements, initial asset-decoding latency, and performance within the fully integrated launcher should still be tested independently.

### 09\. Design Principles

Actual Silhouettes over Geometric Approximations

Use the real pixel boundaries of visual assets rather than approximating their shapes with circles, rectangles, or estimated radii.

Continuous Motion over Independent Effect Sequences

Maintain a unified animation timeline and uninterrupted motion across phase boundaries.

Reverse Reuse over Redundant Animation Design

Reuse the generation mechanism in reverse instead of creating a separate dissolution animation.

Precomputation over Expensive Runtime Processing

Move computationally intensive operations outside the playback loop whenever possible.

All implementation parameters should serve a clear, natural, responsive, and computationally efficient transition experience.
