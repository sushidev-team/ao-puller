<script lang="ts">
  import type { SVGAttributes } from "svelte/elements";

  let { size = 16, color = "currentColor", strokeWidth = 2, ...rest }:
    SVGAttributes<SVGSVGElement> & { size?: number | string; strokeWidth?: number } = $props();
</script>

<!-- Animate the inherited dash offset around a fixed circle, including at odd pixel sizes. -->
<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke={color} stroke-width={strokeWidth} {...rest}>
  <circle cx="12" cy="12" r="9" opacity=".2" />
  <circle cx="12" cy="12" r="9" pathLength="100" stroke-dasharray="75 25" stroke-linecap="round" />
</svg>
