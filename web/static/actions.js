// Baris ikon di bawah tulisan, jalan tanpa muat ulang halaman
const toast = (text) => {
    document.querySelector('.toast')?.remove();
    const box = Object.assign(document.createElement('p'), { className: 'toast', textContent: text });
    box.setAttribute('role', 'status');
    document.body.append(box);
    setTimeout(() => box.remove(), 2500);
};
const linkOf = (form) => new URL(form.dataset.url, location.origin).href;
const copyLink = async (form) => {
    await navigator.clipboard.writeText(linkOf(form));
    toast(form.dataset.copied);
};

const react = async (form, action) => {
    const buttons = [...form.querySelectorAll('[data-kind]')];
    buttons.forEach((b) => b.disabled = true);
    try {
        const res = await fetch(form.getAttribute('action'), { method: 'POST', headers: { Accept: 'application/json' }, body: new URLSearchParams({ action }) });
        if (!res.ok) throw new Error(res.status);
        const data = await res.json();
        for (const b of buttons) {
            const { on, count } = data[b.dataset.kind];
            b.setAttribute('aria-pressed', on);
            b.value = (on ? 'un' : '') + b.dataset.kind;
            const number = b.querySelector('span');
            if (number) number.textContent = count;
        }
    } catch {
        toast(form.dataset.failed);
    }
    buttons.forEach((b) => b.disabled = false);
};

document.addEventListener('submit', async (e) => {
    const form = e.target.closest('.actions');
    if (!form) return;
    e.preventDefault();
    const action = e.submitter.value;
    // Repost = bagiin link. Baru dihitung kalau beneran jadi dibagiin.
    if (action === 'repost') {
        try {
            if (navigator.share) await navigator.share({ title: form.dataset.title, url: linkOf(form) });
            else await copyLink(form);
        } catch (err) {
            if (err.name !== 'AbortError') toast(form.dataset.failed);
            return;
        }
    }
    react(form, action);
});

document.addEventListener('click', async (e) => {
    const item = e.target.closest('.more-menu > div > *');
    if (item) {
        const form = item.closest('.actions');
        if ('copy' in item.dataset) await copyLink(form).catch(() => toast(form.dataset.failed));
        if (item.dataset.share) open(item.dataset.share + encodeURIComponent(form.dataset.title + ' ' + linkOf(form)), '_blank', 'noopener');
    }
    // Pencet di luar atau pilih menu = tutup
    const current = item ? null : e.target.closest('.more-menu');
    document.querySelectorAll('.more-menu[open]').forEach((m) => { if (m !== current) m.open = false; });
});
document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') document.querySelectorAll('.more-menu[open]').forEach((m) => { m.open = false; m.querySelector('summary').focus(); });
});
