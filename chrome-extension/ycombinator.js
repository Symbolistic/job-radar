// Update this with your own cover letter text.
// Use ${company} to dynamically insert the company name.
const COVER_LETTER = (company) =>
    `I'm excited about this opportunity at ${company} and believe my background is a strong match for what your team is looking for.`;

function fillYCTextArea() {
    const textareas = document.querySelectorAll('textarea');

    textareas.forEach((textarea) => {
        const placeholder = textarea.getAttribute('placeholder')?.toLowerCase();

        if (
            placeholder?.includes("here's a little bit about me") &&
            !textarea.value
        ) {
            const companyMatch = document
                .querySelector('div.text-left')
                ?.innerText?.match(/at (.*?)\s?\(/);
            const company = companyMatch ? companyMatch[1] : 'your company';

            textarea.value = COVER_LETTER(company);
            textarea.dispatchEvent(new Event('input', { bubbles: true }));
        }
    });
}

fillYCTextArea();

const observer = new MutationObserver(() => {
    fillYCTextArea();
});

observer.observe(document.body, { childList: true, subtree: true });
