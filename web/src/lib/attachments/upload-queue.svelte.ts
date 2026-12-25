import { newTask, settled, upload, type UploadTarget, type UploadTask } from "./upload.js";

export class UploadQueue {
	#target: UploadTarget;
	#onfailed: (task: UploadTask) => void;
	#tasks = $state.raw<UploadTask[]>([]);
	#sources = new Map<string, File>();
	#aborts = new Map<string, () => void>();
	#sequence = 0;

	constructor(target: UploadTarget, onfailed: (task: UploadTask) => void = () => {}) {
		this.#target = target;
		this.#onfailed = onfailed;
	}

	get tasks(): UploadTask[] {
		return this.#tasks;
	}

	get active(): boolean {
		return this.#tasks.some((task) => !settled(task));
	}

	get landed(): number {
		return this.#tasks.filter((task) => task.state === "done").length;
	}

	begin(files: File[]): string[] {
		return files.map((file) => {
			const taskId = `upload-${(this.#sequence += 1)}`;

			this.#sources.set(taskId, file);
			void this.#run(taskId, file);

			return taskId;
		});
	}

	cancel(taskId: string) {
		this.#aborts.get(taskId)?.();
	}

	retry(taskId: string) {
		const file = this.#sources.get(taskId);

		if (file) void this.#run(taskId, file);
	}

	dismiss(taskId: string) {
		this.#keep((task) => task.id !== taskId);
	}

	clearLanded() {
		this.#keep((task) => task.state !== "done");
	}

	clear() {
		this.#keep((task) => !settled(task));
	}

	#keep(kept: (task: UploadTask) => boolean) {
		this.#tasks = this.#tasks.filter(kept);

		const ids = new Set(this.#tasks.map((task) => task.id));

		for (const held of [this.#sources, this.#aborts]) {
			for (const taskId of held.keys()) if (!ids.has(taskId)) held.delete(taskId);
		}
	}

	#show(task: UploadTask) {
		this.#tasks = this.#tasks.some((held) => held.id === task.id)
			? this.#tasks.map((held) => (held.id === task.id ? task : held))
			: [...this.#tasks, task];

		if (task.state === "failed") this.#onfailed(task);
	}

	async #run(taskId: string, file: File) {
		const task = newTask(taskId, file);

		this.#show(task);

		try {
			await upload(
				this.#target,
				file,
				task,
				(next) => this.#show(next),
				(abort) => this.#aborts.set(taskId, abort)
			);
		} catch {
			this.#show({ ...task, state: "failed", failure: { kind: "unavailable" } });
		}
	}
}
