<script>
export default {
	props: {
		code: { type: String, required: true },
	},

	data() {
		return { copied: false, timer: null };
	},

	beforeUnmount() {
		clearTimeout(this.timer);
	},

	methods: {
		async copy() {
			try {
				await navigator.clipboard.writeText(this.code);
				this.copied = true;
				clearTimeout(this.timer);
				this.timer = setTimeout(() => (this.copied = false), 2000);
			} catch {
				// The Clipboard API can be unavailable on plain HTTP or denied by the browser.
				window.prompt("Copy this one-time code", this.code);
			}
		},
	},
};
</script>

<template>
	<button
		type="button"
		class="btn btn-sm btn-outline-primary float-end ms-2 font-monospace text-nowrap privacy"
		:aria-label="copied ? 'Copied ' + code : 'Copy one-time code ' + code"
		:title="copied ? 'Copied' : 'Copy one-time code'"
		@click.stop.prevent="copy"
		@keydown.stop
	>
		<i class="bi" :class="copied ? 'bi-check-lg' : 'bi-clipboard'" aria-hidden="true"></i>
		{{ code }}
	</button>
</template>
