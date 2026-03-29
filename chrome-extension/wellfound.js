// Update this with your own cover letter text.
// Use ${company} to dynamically insert the company name.
const COVER_LETTER = (company) =>
    `I'm excited about this opportunity at ${company} and believe my background is a strong match for what your team is looking for.`;

function fillDynamicTextareas() {
    const fieldGroups = document.querySelectorAll('label');

    fieldGroups.forEach((label) => {
        const question = label.innerText.toLowerCase();
        const textarea = label.querySelector('textarea');

        if (!textarea || textarea.value) return;

        if (
            question.includes('what interests you') ||
            question.includes('cover letter')
        ) {
            const company =
                document
                    .querySelector('div.text-lg')
                    ?.innerText?.replace('Apply to ', '') || 'your company';

            textarea.value = COVER_LETTER(company);
            textarea.dispatchEvent(new Event('input', { bubbles: true }));
        }
    });
}

fillDynamicTextareas();

const observer = new MutationObserver(() => {
    fillDynamicTextareas();
});

observer.observe(document.body, { childList: true, subtree: true });
