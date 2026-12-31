import type { jsPDF } from 'jspdf';

/** Makes 288 pixels per inch from 96. Without a whole number, there are thin lines between cells. */
const scale = 3;

/** What the fonts of every PDF reader have. Other words are only in the picture. */
const latin = /^[\x20-\xffŒœŠšŽžŸ€–—‘’“”„…•™]+$/;

/** Saves the paper as a PDF file. It's a picture, with invisible text on it that can be searched and copied. */
export async function savePdf(paper: HTMLElement, name: string) {
    const pdf = await pdfOfPapers([paper], name);

    pdf.save(`${name}.pdf`);
}

/** Saves several papers as one PDF file, each paper on its own page, in the order they're given. */
export async function savePdfs(papers: HTMLElement[], name: string) {
    const pdf = await pdfOfPapers(papers, name);

    pdf.save(name.endsWith('.pdf') ? name : `${name}.pdf`);
}

export async function pdfOfPapers(papers: HTMLElement[], name: string) {
    const [{ domToJpeg }, { jsPDF }] = await Promise.all([import('modern-screenshot'), import('jspdf')]);

    let pdf: jsPDF | undefined;

    for (const paper of papers) {
        // Until they're there, the text can still move...
        await Promise.all([
            document.fonts.ready,
            ...Array.from(paper.querySelectorAll('img'), (image) => image.decode()),
        ]);

        const { width, height, left, top } = paper.getBoundingClientRect();
        const picture = await domToJpeg(paper, { scale, quality: 0.95 });

        if (pdf) {
            pdf.addPage([width, height], width > height ? 'landscape' : 'portrait');
        } else {
            pdf = new jsPDF({ unit: 'px', hotfixes: ['px_scaling'], format: [width, height], compress: true });
            pdf.setProperties({ title: name });
        }

        pdf.addImage(picture, 'JPEG', 0, 0, width, height);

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
    }

    return pdf!;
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
