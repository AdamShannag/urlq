import { QueryStore, type Schema } from '@adamshannag/urlq';
import { Urlq } from '@adamshannag/urlq-svelte';
import { kitLocation } from '@adamshannag/urlq-svelte/kit';
import { adapters, ApiError, fetchPosts, fetchSchema, type Adapter, type PostsResponse } from '@urlq-demo/shared';

export class Playground {
	readonly store = new QueryStore({ location: kitLocation() });
	readonly urlq = new Urlq(this.store);

	schema = $state.raw<Schema>();
	adapter = $state<Adapter>(stored());
	result = $state.raw<PostsResponse>();
	error = $state.raw<ApiError | Error>();
	loading = $state(false);

	constructor() {
		$effect(() => {
			const controller = new AbortController();
			fetchSchema(controller.signal).then(
				(schema) => {
					this.store.setSchema(schema);
					this.schema = schema;
				},
				(err) => this.fail(err)
			);
			return () => controller.abort();
		});

		$effect(() => {
			localStorage.setItem('urlq.adapter', this.adapter);
		});

		$effect(() => {
			if (!this.schema) return;
			const { adapter } = this;
			const { search, error } = this.urlq;
			if (error) {
				this.error = error;
				return;
			}
			const controller = new AbortController();
			const timer = setTimeout(() => {
				this.loading = true;
				fetchPosts(adapter, search, controller.signal)
					.then((result) => {
						this.result = result;
						this.error = undefined;
					}, (err) => this.fail(err))
					.finally(() => {
						if (!controller.signal.aborted) this.loading = false;
					});
			}, 150);
			return () => {
				clearTimeout(timer);
				controller.abort();
			};
		});
	}

	private fail(err: unknown) {
		if (err instanceof DOMException && err.name === 'AbortError') return;
		this.error = err instanceof Error ? err : new Error(String(err));
	}
}

function stored(): Adapter {
	const saved = localStorage.getItem('urlq.adapter');
	return adapters.find((a) => a === saved) ?? 'goqu';
}
