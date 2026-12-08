// Copies text that has to be fetched first. Safari only allows clipboard writes
// during the click itself, so the write starts now with a promise of the text
// (ClipboardItem) instead of awaiting the fetch and writing afterwards.
export async function copyLater(text: Promise<string>): Promise<void> {
    if (typeof ClipboardItem !== 'undefined') {
        const blob = text.then((value) => new Blob([value], { type: 'text/plain' }));
        await navigator.clipboard.write([new ClipboardItem({ 'text/plain': blob })]);
        return;
    }
    await navigator.clipboard.writeText(await text);
}
