<script lang="ts">
	import '../app.css';
	import '@fontsource-variable/quicksand';

	import { ModeWatcher } from 'mode-watcher';
	import { ClientResponseError } from 'pocketbase';
	import { onMount } from 'svelte';

	import { pb } from '#lib/pb.svelte.ts';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';

	import Header from './Header.svelte';

	let { children } = $props();

	onMount(() => {
		pb.collection('users')
			.authRefresh()
			.catch((err) => {
				if (err instanceof ClientResponseError && err.status === 401) {
					return;
				} else {
					// eslint-disable-next-line no-console
					console.error(err);
				}
			});
	});

	onMount(() => {
		const hash = page.url.hash;
		const parts = hash.substring(1).split(':');
		if (parts.length !== 2) {
			return;
		}

		pb.collection('users')
			.authWithOTP(parts[0], parts[1])
			// eslint-disable-next-line no-console
			.catch(console.error)
			.finally(() => {
				goto('#');
			});
	});

	// onMount(async () => {
	// 	const adblock = await detectAdblock();
	// 	umami.identify({
	// 		adblock,
	// 		noAdblock: adblock ? undefined : true,
	// 		yesAdblock: adblock ? true : undefined
	// 	});
	// });

	// $effect(() => {
	// 	console.log(page.url.pathname);
	// 	if (page.url.pathname.startsWith('/blog')) {
	// 		localStorage.setItem('visitedBlog', 'true');
	// 	}
	// });
</script>

<svelte:head>
	<title>told-you.so</title>
	<meta
		name="description"
		content="A message time capsule 🔮. Write a prediction, save it for the future, and tell them so!"
	/>

	<script
		src="/trends"
		defer
		data-exclude-search="true"
		data-exclude-hash="true"
		data-website-id="821e5fc6-a962-4674-9797-9e3ac207e55e"
	></script>
</svelte:head>

<ModeWatcher defaultMode="dark" defaultTheme="dark" />
<div class="min-h-dvh w-full">
	<Header />
	{@render children()}
</div>
