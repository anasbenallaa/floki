/** Makes 288 pixels per inch from 96. Without a whole number, there are thin lines between cells. */
const scale = 3;

/** What the fonts of every PDF reader have. Other words are only in the picture. */
const latin = /^[\x20-\xffŒœŠšŽžŸ€–—‘’“”„…•™]+$/;

/** Saves the paper as a PDF file. It's a picture, with invisible text on it that can be searched and copied. */
export async function savePdf(paper: HTMLElement, name: string) {
    const [{ domToJpeg }, { jsPDF }] = await Promise.all([import('modern-screenshot'), import('jspdf')]);

    // Until they're there, the text can still move...
    await Promise.all([document.fonts.ready, ...Array.from(paper.querySelectorAll('img'), (image) => image.decode())]);

    const { width, height, left, top } = paper.getBoundingClientRect();
    const pdf = new jsPDF({ unit: 'px', hotfixes: ['px_scaling'], format: [width, height], compress: true });

    pdf.setProperties({ title: name });
    pdf.addImage(await domToJpeg(paper, { scale, quality: 0.95 }), 'JPEG', 0, 0, width, height);

    for (const { word, fontSize, box } of wordsIn(paper)) {
        if (!latin.test(word)) continue;

        pdf.setFontSize(fontSize * 0.75);
        // The space keeps it apart from the next one...
        pdf.text(`${word} `, box.left - left, box.top - top + box.height / 2, {
            baseline: 'middle',
            horizontalScale: box.width / pdf.getTextWidth(word),
            renderingMode: 'invisible',
        });
    }

    pdf.save(`${name}.pdf`);
}

function* wordsIn(element: HTMLElement) {
    const texts = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
    const range = document.createRange();

    while (texts.nextNode()) {
        const text = texts.currentNode as Text;
        const fontSize = parseFloat(getComputedStyle(text.parentElement!).fontSize);

        for (const { 0: word, index } of text.data.matchAll(/\S+/g)) {
            range.setStart(text, index);
            range.setEnd(text, index + word.length);

            yield { word, fontSize, box: range.getBoundingClientRect() };
        }
    }
}
