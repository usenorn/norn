<svg
	aria-hidden="true"
	data-slot="mail-stitch"
	viewBox="-184 -32 368 64"
	fill="none"
	stroke="var(--thread)"
	stroke-linecap="round"
	stroke-linejoin="round"
>
	<path class="thread" pathLength="1" stroke-width="2.6"
		d="M-184 2 C-139 -18 -116 16 -76 1 S-43 -17 -24 -11 L-3 4 Q0 6 3 4 L24 -11 Q35 -18 50 -5 C89 18 123 -17 184 3" />
	<path class="envelope" stroke-width="2.8" pathLength="1"
		d="M24 -11 V10 Q24 17 17 17 H-17 Q-24 17 -24 10 V-10 Q-24 -17 -17 -17 H17 Q24 -17 24 -11 Z" />
	<path class="fold" stroke-width="2.8" pathLength="1" d="M-24 -11 L-3 4 Q0 6 3 4 L24 -11" />
</svg>

<style>
	svg {
		display: block;
		width: 100%;
		height: 64px;
	}

	.thread {
		opacity: 0;
		stroke-dasharray: .46 1.54;
		animation: travel 700ms ease-in-out;
	}

	.envelope,
	.fold {
		stroke-dasharray: 1;
		animation: sew 450ms ease-in-out 310ms backwards;
	}

	.fold {
		animation-duration: 145ms;
		animation-delay: 276ms;
	}

	@keyframes travel {
		from { opacity: 1; stroke-dashoffset: .46; }
		to { opacity: 1; stroke-dashoffset: -1; }
	}

	@keyframes sew {
		from { stroke-dashoffset: 1; }
		to { stroke-dashoffset: 0; }
	}
</style>
