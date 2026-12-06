import SignaturePad, { type PointGroup } from 'signature_pad';

/** The blue of a ballpoint pen, which signatures are in unless a design says otherwise. */
export const penBlue = '#1f3b9b';

const scale = 4;
const margin = 4;

/** Draws the strokes on an image without empty space around them, large enough to print. */
export async function signatureImage(strokes: PointGroup[]) {
    const points = strokes.flatMap((stroke) => stroke.points);
    const left = Math.min(...points.map((point) => point.x)) - margin;
    const top = Math.min(...points.map((point) => point.y)) - margin;
    const canvas = document.createElement('canvas');

    canvas.width = (Math.max(...points.map((point) => point.x)) + margin - left) * scale;
    canvas.height = (Math.max(...points.map((point) => point.y)) + margin - top) * scale;
    canvas.getContext('2d')!.setTransform(scale, 0, 0, scale, -left * scale, -top * scale);
    new SignaturePad(canvas).fromData(strokes);

    const blob = await new Promise<Blob>((resolve) => canvas.toBlob((image) => resolve(image!)));

    return new File([blob], 'signature.png', { type: 'image/png' });
}
