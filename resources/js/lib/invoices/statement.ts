import type { jsPDF } from 'jspdf';

import { formatDate, today } from '@/lib/dates';
import { currencyOfInvoice, incomeCurrency, quarterOf } from '@/lib/income';
import type { IssuedInvoice } from '@/lib/invoices/issued';
import { descriptionOf } from '@/lib/invoices/list';
import type { InvoiceOrganization } from '@/lib/invoices/variables';
import { formatMoney } from '@/lib/money';

/** A4, in points. */
const page = { width: 595.28, height: 841.89, margin: 40 };
const content = page.width - page.margin * 2;
const footerTop = page.height - 40;

const ink = '#171717';
const muted = '#737373';
const rule = '#e5e5e5';
const band = '#f5f5f5';

/** Where each column starts, and how wide it is. The amounts line up on their right edge. */
const columns = [
    { key: 'date', label: 'Date', width: 64 },
    { key: 'number', label: 'Invoice', width: 58 },
    { key: 'client', label: 'Client', width: 108 },
    { key: 'description', label: 'Description', width: 125 },
    { key: 'amount', label: 'Amount', width: 80, alignsRight: true },
    { key: 'balance', label: 'Running total', width: 80, alignsRight: true },
] as const;

type Column = (typeof columns)[number]['key'];

const rowHeight = 20;
const padding = 6;

/** What the fonts of every PDF reader have, which jsPDF can write without a font of its own. */
const unprintable = /[^\x20-\x7e\xa0-\xffŒœŠšŽžŸ€–—‘’“”„…•™]/g;
const printable = (text: string) => text.replace(/−/g, '-').replace(unprintable, '?');

const money = (cents: number) => printable(formatMoney(cents, incomeCurrency));

/** The invoices in dirhams that were paid in a year, by the day that they were issued. Euros aren't added to them. */
export function paidIn(invoices: IssuedInvoice[], year: string) {
    return invoices
        .filter(
            (invoice) =>
                !invoice.proforma &&
                currencyOfInvoice(invoice) === incomeCurrency &&
                invoice.issued_on.startsWith(`${year}-`),
        )
        .sort(
            (a, b) =>
                a.issued_on.localeCompare(b.issued_on) || a.number.localeCompare(b.number, 'en', { numeric: true }),
        );
}

/** Saves the invoices of a year as a PDF, laid out like the statement of a bank account. */
export async function saveStatement(invoices: IssuedInvoice[], organization: InvoiceOrganization, year: string) {
    const { jsPDF } = await import('jspdf');
    const pdf = new jsPDF({ unit: 'pt', format: 'a4', compress: true });
    const listed = paidIn(invoices, year);
    const name = detailOf(organization, 'name') || organization.label;
    const title = `Invoice statement ${year}`;

    pdf.setProperties({ title: `${name} - ${title}`, subject: title, creator: name });

    let y = drawHeading(pdf, organization, name, year);
    y = drawSummary(pdf, listed, year, y + 22);
    y = drawTable(pdf, listed, year, y + 26);
    drawClosingNote(pdf, year, y + 18);
    drawFooters(pdf, `${name} · ${title}`);

    pdf.save(`${name} - ${title}.pdf`);
}

function detailOf({ details }: InvoiceOrganization, key: string) {
    return details.find((detail) => detail.key === key)?.value.trim() ?? '';
}

/** Who the statement is from on the left, and what it covers on the right. Returns where it ends. */
function drawHeading(pdf: jsPDF, organization: InvoiceOrganization, name: string, year: string) {
    const left = page.margin;
    const right = page.width - page.margin;
    const top = 56;

    // The heading on the right takes the rest...
    const room = content - 170;
    write(pdf, fit(pdf, printable(name), room, 15, true), left, top, { size: 15, bold: true });
    const identifiers = ['ice', 'fiscal_id', 'patente', 'cnss']
        .map((key) => {
            const detail = organization.details.find((detail) => detail.key === key);

            return detail?.value.trim() ? `${detail.label} ${detail.value.trim()}` : '';
        })
        .filter(Boolean)
        .join('  ·  ');
    const city = [detailOf(organization, 'zip_code'), detailOf(organization, 'city')].filter(Boolean).join(' ');
    const lines = [
        detailOf(organization, 'profession'),
        detailOf(organization, 'address'),
        city,
        identifiers,
        [detailOf(organization, 'phone'), detailOf(organization, 'email')].filter(Boolean).join('  ·  '),
    ].filter(Boolean);
    lines.forEach((line, index) =>
        write(pdf, fit(pdf, printable(line), room, 8.5), left, top + 18 + index * 12.5, { size: 8.5, color: muted }),
    );

    write(pdf, 'Invoice statement', right, top, { size: 15, bold: true, alignsRight: true });
    const period = [
        ['Period', `Jan 1 - Dec 31, ${year}`],
        ['Issued on', formatDate(today())],
        ['Currency', incomeCurrency],
    ];
    period.forEach(([label, value], index) => {
        const lineY = top + 18 + index * 12.5;
        write(pdf, value, right, lineY, { size: 8.5, alignsRight: true });
        write(pdf, label, right - 110, lineY, { size: 8.5, color: muted });
    });

    const bottom = top + 18 + Math.max(lines.length, period.length) * 12.5;
    pdf.setDrawColor(ink);
    pdf.setLineWidth(1.2);
    pdf.line(left, bottom, right, bottom);

    return bottom;
}

/** The count, what every quarter came to, and the total of the year, like the summary of an account. */
function drawSummary(pdf: jsPDF, invoices: IssuedInvoice[], year: string, top: number) {
    const quarters = [1, 2, 3, 4].map((quarter) =>
        sumOf(invoices.filter(({ issued_on }) => quarterOf(issued_on) === quarter)),
    );
    const cells = [
        { label: 'Invoices', value: String(invoices.length) },
        ...quarters.map((total, index) => ({ label: `Q${index + 1} ${year}`, value: money(total) })),
        { label: `Total ${year}`, value: money(sumOf(invoices)), isTotal: true },
    ];
    const height = 46;
    // The count is short, and the total of the year is the widest.
    const widths = [56, 88, 88, 88, 88];
    widths.push(content - widths.reduce((sum, width) => sum + width, 0));

    pdf.setFillColor(band);
    pdf.roundedRect(page.margin, top, content, height, 6, 6, 'F');
    let x = page.margin + 12;
    cells.forEach(({ label, value, isTotal }, index) => {
        const room = widths[index] - 18;
        write(pdf, label, x, top + 17, { size: 7.5, color: muted });
        write(pdf, value, x, top + 32, { size: sizeToFit(pdf, value, room, isTotal ? 10 : 9, true), bold: true });
        x += widths[index];
    });

    return top + height;
}

/** Every invoice with the total so far, a line for each quarter that had any, and the total of the year. */
function drawTable(pdf: jsPDF, invoices: IssuedInvoice[], year: string, top: number) {
    let y = drawColumnHeadings(pdf, top);

    if (invoices.length === 0) {
        write(pdf, `No invoice was paid in ${year}.`, page.margin + padding, y + 22, { size: 9, color: muted });

        return y + 34;
    }

    let balance = 0;
    invoices.forEach((invoice, index) => {
        balance += invoice.total;
        y = roomFor(pdf, y);
        if (index % 2 === 1) {
            pdf.setFillColor('#fafafa');
            pdf.rect(page.margin, y, content, rowHeight, 'F');
        }
        drawRow(pdf, y, {
            date: formatDate(invoice.issued_on),
            number: invoice.number,
            client: invoice.customer.name,
            description: descriptionOf(invoice),
            amount: money(invoice.total),
            balance: money(balance),
        });
        y += rowHeight;

        const quarter = quarterOf(invoice.issued_on);
        const next = invoices[index + 1];
        if (!next || quarterOf(next.issued_on) !== quarter) {
            const ofQuarter = invoices.filter(({ issued_on }) => quarterOf(issued_on) === quarter);
            y = roomFor(pdf, y);
            y = drawTotal(pdf, y, `Total Q${quarter} ${year} · ${count(ofQuarter.length)}`, sumOf(ofQuarter), band);
        }
    });

    y = roomFor(pdf, y);
    pdf.setDrawColor(ink);
    pdf.setLineWidth(1);
    pdf.line(page.margin, y, page.margin + content, y);

    return drawTotal(pdf, y, `Total ${year} · ${count(invoices.length)}`, sumOf(invoices), '#ffffff', true);
}

/** Starts a new page when the next line wouldn't fit, with the headings again. Returns where the line goes. */
function roomFor(pdf: jsPDF, y: number) {
    if (y + rowHeight <= footerTop - 12) return y;

    pdf.addPage();

    return drawColumnHeadings(pdf, page.margin);
}

function drawColumnHeadings(pdf: jsPDF, top: number) {
    pdf.setFillColor(ink);
    pdf.rect(page.margin, top, content, rowHeight, 'F');

    let x = page.margin;
    for (const { label, width, ...column } of columns) {
        const alignsRight = 'alignsRight' in column;
        write(pdf, label, alignsRight ? x + width - padding : x + padding, top + rowHeight / 2, {
            size: 7.5,
            bold: true,
            color: '#ffffff',
            alignsRight,
        });
        x += width;
    }

    return top + rowHeight;
}

function drawRow(pdf: jsPDF, y: number, cells: Record<Column, string>) {
    let x = page.margin;
    for (const { key, width, ...column } of columns) {
        const alignsRight = 'alignsRight' in column;
        const bold = key === 'number';
        const room = width - padding * 2;
        const text = printable(cells[key]);
        // An amount is never cut: it gets smaller instead.
        write(
            pdf,
            alignsRight ? text : fit(pdf, text, room, 8, bold),
            alignsRight ? x + width - padding : x + padding,
            y + rowHeight / 2,
            {
                size: alignsRight ? sizeToFit(pdf, text, room, 8, bold) : 8,
                bold,
                alignsRight,
            },
        );
        x += width;
    }

    pdf.setDrawColor(rule);
    pdf.setLineWidth(0.5);
    pdf.line(page.margin, y + rowHeight, page.margin + content, y + rowHeight);
}

/** A line of the table with a total in the column of the amounts. */
function drawTotal(pdf: jsPDF, y: number, label: string, total: number, fill: string, isLast = false) {
    pdf.setFillColor(fill);
    pdf.rect(page.margin, y, content, rowHeight, 'F');

    const amountRight = page.margin + columns.slice(0, 5).reduce((sum, { width }) => sum + width, 0) - padding;
    write(pdf, label, page.margin + padding, y + rowHeight / 2, { size: isLast ? 9 : 8, bold: true });
    write(pdf, money(total), amountRight, y + rowHeight / 2, { size: isLast ? 9 : 8, bold: true, alignsRight: true });

    return y + rowHeight;
}

function drawClosingNote(pdf: jsPDF, year: string, top: number) {
    let y = top + 10;
    if (y + 24 > footerTop - 12) {
        pdf.addPage();
        y = page.margin + 10;
    }
    const note = `This statement lists the invoices issued from January 1 to December 31, ${year} that were paid, with the total so far after each one. Proformas that weren't paid are left out.`;

    pdf.setFont('helvetica', 'normal');
    pdf.setFontSize(7.5);
    pdf.setTextColor(muted);
    pdf.text(pdf.splitTextToSize(note, content), page.margin, y);
}

/** What the statement is and the page, at the bottom of every page, once their count is known. */
function drawFooters(pdf: jsPDF, label: string) {
    const pages = pdf.getNumberOfPages();

    for (let number = 1; number <= pages; number++) {
        pdf.setPage(number);
        pdf.setDrawColor(rule);
        pdf.setLineWidth(0.5);
        pdf.line(page.margin, footerTop, page.width - page.margin, footerTop);
        write(pdf, printable(label), page.margin, footerTop + 14, { size: 7.5, color: muted });
        write(pdf, `Page ${number} of ${pages}`, page.width - page.margin, footerTop + 14, {
            size: 7.5,
            color: muted,
            alignsRight: true,
        });
    }
}

interface TextStyle {
    size: number;
    bold?: boolean;
    color?: string;
    alignsRight?: boolean;
}

function write(pdf: jsPDF, text: string, x: number, y: number, { size, bold, color = ink, alignsRight }: TextStyle) {
    pdf.setFont('helvetica', bold ? 'bold' : 'normal');
    pdf.setFontSize(size);
    pdf.setTextColor(color);
    pdf.text(printable(text), x, y, { baseline: 'middle', align: alignsRight ? 'right' : 'left' });
}

/** Cuts a text that's wider than its room, with an ellipsis at the end. */
function fit(pdf: jsPDF, text: string, width: number, size: number, bold = false) {
    pdf.setFont('helvetica', bold ? 'bold' : 'normal');
    pdf.setFontSize(size);
    if (pdf.getTextWidth(text) <= width) return text;

    let end = text.length;
    while (end > 0 && pdf.getTextWidth(`${text.slice(0, end).trimEnd()}…`) > width) end--;

    return `${text.slice(0, end).trimEnd()}…`;
}

/** The font size, down from size, at which a text fits its room. */
function sizeToFit(pdf: jsPDF, text: string, width: number, size: number, bold = false) {
    pdf.setFont('helvetica', bold ? 'bold' : 'normal');
    pdf.setFontSize(size);
    const natural = pdf.getTextWidth(printable(text));

    return natural <= width ? size : Math.floor(((size * width) / natural) * 10) / 10;
}

const sumOf = (invoices: IssuedInvoice[]) => invoices.reduce((sum, { total }) => sum + total, 0);

const count = (amount: number) => `${amount} ${amount === 1 ? 'invoice' : 'invoices'}`;
