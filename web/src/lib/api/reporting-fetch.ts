export function reportingFetch(onprogress: (share: number) => void) {
	return async (request: Request): Promise<Response> => {
		const body = await request.blob();

		return new Promise((resolve, reject) => {
			const sending = new XMLHttpRequest();
			const abort = () => sending.abort();

			sending.open(request.method, request.url);
			request.headers.forEach((value, name) => sending.setRequestHeader(name, value));

			sending.upload.onprogress = ({ lengthComputable, loaded, total }) => {
				if (lengthComputable && total > 0) onprogress(loaded / total);
			};
			sending.onload = () =>
				resolve(
					new Response(sending.responseText || null, {
						status: sending.status,
						headers: {
							"content-type": sending.getResponseHeader("content-type") ?? "application/json",
						},
					})
				);
			sending.onerror = () => reject(new TypeError("The connection dropped."));
			sending.onabort = () => reject(new DOMException("Stopped.", "AbortError"));
			sending.onloadend = () => request.signal.removeEventListener("abort", abort);

			if (request.signal.aborted) return reject(new DOMException("Stopped.", "AbortError"));

			request.signal.addEventListener("abort", abort);
			sending.send(body);
		});
	};
}
