const maxSize = 512;

/** Crops an image to a small square, and fails for a file that the browser can't read as an image. */
export async function squareImage(file: File) {
    const image = await createImageBitmap(file);
    const side = Math.min(image.width, image.height);
    const size = Math.min(side, maxSize);
    const canvas = new OffscreenCanvas(size, size);
    const context = canvas.getContext('2d')!;

    context.imageSmoothingQuality = 'high';
    context.drawImage(image, (image.width - side) / 2, (image.height - side) / 2, side, side, 0, 0, size, size);

    return new File([await canvas.convertToBlob({ type: 'image/webp', quality: 0.9 })], file.name);
}
