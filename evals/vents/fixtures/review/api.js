export async function newest(fetcher, render, query) {
  const response = await fetcher("/api?q=" + query);
  render(await response.json());
}
export function attach(button, refresh) {
  button.addEventListener("click", () => refresh());
  return () => button.removeEventListener("click", () => refresh());
}
