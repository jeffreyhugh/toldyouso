<script lang="ts">
	import { DateTime } from 'luxon';

	import MaxWidthForm from '#lib/MaxWidthForm.svelte';
	import { pb, pbAuth } from '#lib/pb.svelte.ts';
	import type { MessagesRecord } from '#lib/pb.types.ts';
	import SignInModal from '#lib/SignInModal.svelte';
	import { resolve } from '$app/paths';

	import CopyButton from './CopyButton.svelte';
	import ShareButton from './ShareButton.svelte';
	import SmallCountdown from './SmallCountdown.svelte';

	type Message_t = MessagesRecord & {
		dtAvailable: DateTime;
		dtCreated: DateTime;
		_isLocal: boolean;
	};

	const messagesPromise = $derived.by(() => {
		const _ = pbAuth.email;
		return (async () => {
			const list = await pb
				.collection('messages')
				.getFullList<MessagesRecord>()
				.then((rows) => {
					return rows.map(
						(row) =>
							({
								...row,
								dtAvailable: DateTime.fromSQL(row.available),
								dtCreated: DateTime.fromSQL(row.created),
								_isLocal: false
							}) as Message_t
					);
				})
				.catch(() => {
					return [] as Message_t[];
				});

			const localIDs = (window.localStorage.getItem('messageIDs') ?? '').split(',');

			const fetchLocalMessages: Promise<Message_t | null>[] = [];
			for (const id of localIDs) {
				if (!id) continue;

				if (list.findIndex((el) => el.id === id) !== -1) {
					continue;
				}
				fetchLocalMessages.push(
					pb
						.collection('messages')
						.getOne<MessagesRecord>(id)
						.then((rec) => {
							return {
								...rec,
								dtAvailable: DateTime.fromSQL(rec.available),
								dtCreated: DateTime.fromSQL(rec.created),
								_isLocal: true
							} as Message_t;
						})
						.catch((err) => {
							// eslint-disable-next-line no-console
							console.warn('could not fetch local message', err);
							return null;
						})
				);
			}

			const localMessages = await Promise.allSettled(fetchLocalMessages);
			for (const lm of localMessages) {
				if (lm.status === 'rejected') continue;
				if (lm.value === null) continue;

				list.push(lm.value);
			}
			return list;
		})();
	});
</script>

<svelte:head>
	<title>told-you.so · my messages</title>
</svelte:head>

<MaxWidthForm>
	{#await messagesPromise}
		<div class="text-center">Loading...</div>
	{:then messages}
		{const [available, upcoming] = $derived.by(() => {
			const sorted = messages
				.map((row) => ({
					...row,
					dtCreated: DateTime.fromSQL(row.created),
					dtAvailable: DateTime.fromSQL(row.available)
				}))
				.sort((a, b) => a.dtAvailable.diff(b.dtAvailable).as('seconds'));
			const _available = [] as Message_t[];
			const _upcoming = [] as Message_t[];
			for (const row of sorted) {
				if (row.dtAvailable.diffNow().as('milliseconds') < 0) {
					_available.unshift(row);
				} else {
					_upcoming.push(row);
				}
			}

			return [_available, _upcoming];
		})}
		{#if upcoming.length === 0 && available.length === 0}
			<div class="flex w-full flex-col items-center lowercase">
				<div>😦 No messages to display</div>
				<div class="mt-4 flex justify-center gap-4">
					<a href={resolve('/')} class="btn btn-primary bg-vibrant font-bold lowercase">
						🔮 Save a message
					</a>
					<div class="w-auto"><SignInModal email={pbAuth.email} /></div>
				</div>
			</div>
		{:else}
			<SignInModal email={pbAuth.email} />

			<div class="divider my-2 lowercase">Upcoming</div>
			{#each upcoming as row (row.id)}
				{@render messageCard(row)}
			{/each}

			<div class="divider mt-6 mb-2 lowercase">Available</div>
			{#each available as row (row.id)}
				{@render messageCard(row)}
			{/each}
		{/if}
	{/await}
</MaxWidthForm>

{#snippet messageCard(row: Message_t)}
	<div class="bg-base-200 rounded-box flex flex-col gap-2 p-4">
		<div class="flex justify-between">
			<div class="flex flex-col">
				<div class="text-sm font-bold lowercase">Created</div>
				<div class="lowercase">{row.dtCreated.toRelative()}</div>
			</div>
			<div class="flex flex-col items-end">
				<div class="text-sm font-bold lowercase">Available</div>
				<div class="lowercase"><SmallCountdown availableAt={row.dtAvailable} /></div>
			</div>
		</div>
		<div class="flex items-center justify-end gap-2">
			{#if row.encrypted}
				<div title="This message is encrypted with a password" class="cursor-help px-2 select-none">
					🔒
				</div>
			{/if}
			{#if !row._isLocal}
				<div
					title="This message is associated with your account"
					class="cursor-help px-2 select-none"
				>
					☁️
				</div>
			{/if}
			<ShareButton id={row.id || ''} />
			<CopyButton id={row.id || ''} />
			<a
				class={[
					'btn btn-sm font-bold lowercase',
					row.dtAvailable.diffNow().as('milliseconds') < 0 ? 'btn-primary bg-vibrant' : 'btn-ghost'
				]}
				href={resolve(`messages/${row.id}`)}
			>
				💨 Go to message
			</a>
		</div>
	</div>
{/snippet}
