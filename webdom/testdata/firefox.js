// Runs the same calls as firefox_test.go. Elements and text nodes are passed as
// their position in w.els and w.texts.

const show = n => {
	switch (n.nodeType) {
	case Node.TEXT_NODE: return `T(${n.data})`;
	case Node.COMMENT_NODE: return `C(${n.data})`;
	case Node.DOCUMENT_TYPE_NODE: return 'D';
	}
	let s = '';
	if (n.nodeType === Node.ELEMENT_NODE) {
		s = '<' + n.localName + [...n.attributes].map(a => ` ${a.name}=${a.value}`).join('') + '>';
	}
	return s + [...(n.content ?? n).childNodes].map(show).join('') + '/';
};

// names describes elements by their position.
const names = (w, ...elems) => elems.map(e => {
	if (!e) return 'nil';
	const i = w.els.indexOf(e);
	return i < 0 ? '?' : String(i);
}).join(' ');

// node returns the node an argument stands for, and creates it if it is a new one.
const node = (w, arg) => {
	switch (arg) {
	case null: return null;
	case 'new text': w.texts.push(w.doc.createTextNode('n')); return w.texts.at(-1);
	case 'new element': w.els.push(w.doc.createElement('B')); return w.els.at(-1);
	}
	return typeof arg === 'string' ? w.texts[+arg.slice(1)] : w.els[arg];
};

const withNodes = method => (w, e, ...args) => { e[method](...args.map(a => node(w, a))); };
const optional = v => `${v ?? ''}|${v != null}`;

const calls = {
	append: withNodes('append'),
	prepend: withNodes('prepend'),
	before: withNodes('before'),
	after: withNodes('after'),
	replaceWith: withNodes('replaceWith'),
	replaceChildren: withNodes('replaceChildren'),
	appendChild: withNodes('appendChild'),
	insertBefore: withNodes('insertBefore'),
	replaceChild: withNodes('replaceChild'),
	removeChild: withNodes('removeChild'),
	remove: (w, e) => { e.remove(); },
	insertAdjacentHTML: (w, e, position, s) => { e.insertAdjacentHTML(position, s); },
	insertAdjacentElement: (w, e, position, i) => { e.insertAdjacentElement(position, w.els[i]); },
	insertAdjacentText: (w, e, position) => { e.insertAdjacentText(position, 'n'); },
	setTextContent: (w, e, s) => { e.textContent = s; },
	setInnerHTML: (w, e, s) => { e.innerHTML = s; },
	setOuterHTML: (w, e, s) => { e.outerHTML = s; },
	cloneNode: (w, e, deep) => { w.els.push(e.cloneNode(deep)); },

	textContent: (w, e) => e.textContent,
	navigate: (w, e) => names(w, e.parentElement, e.firstElementChild, e.lastElementChild,
		e.nextElementSibling, e.previousElementSibling, ...e.children) + ` ${e.tagName} ${e.id}`,
	contains: (w, e, arg) => {
		const n = node(w, arg);
		return [e.contains(n), w.doc.contains(n), e.contains(null)].join(' ');
	},
	isConnected: (w, e) => String(e.isConnected),
	isEqualNode: (w, e, arg) => [node(w, arg), e.cloneNode(true), e.cloneNode(false), null]
		.map(n => e.isEqualNode(n)).join(' '),

	getAttribute: (w, e, name) => optional(e.getAttribute(name)),
	setAttribute: (w, e, name) => { e.setAttribute(name, 'v w'); },
	removeAttribute: (w, e, name) => { e.removeAttribute(name); },
	toggleAttribute: (w, e, ...args) => String(e.toggleAttribute(...args)),
	getAttributeNames: (w, e) => e.getAttributeNames().join(),
	setID: (w, e) => { e.id = 'x'; },
	setClassName: (w, e, s) => { e.className = s; return e.className; },

	classAdd: (w, e, ...args) => { e.classList.add(...args); },
	classRemove: (w, e, ...args) => { e.classList.remove(...args); },
	classToggle: (w, e, ...args) => String(e.classList.toggle(...args)),
	classReplace: (w, e, ...args) => String(e.classList.replace(...args)),
	classValues: (w, e) => `${[...e.classList]} ${e.classList.contains('a')}`,

	dataGet: (w, e, name) => optional(e.dataset[name]),
	dataSet: (w, e, name) => { e.dataset[name] = 'v'; },
	dataDelete: (w, e, name) => { delete e.dataset[name]; },
	dataAll: (w, e) => Object.keys(e.dataset).sort().map(k => `${k}=${e.dataset[k]}`).join(),

	querySelector: (w, e, s) => names(w, e.querySelector(s)),
	querySelectorAll: (w, e, s) => names(w, ...e.querySelectorAll(s)),
	closest: (w, e, s) => names(w, e.closest(s)),
	matches: (w, e, s) => String(e.matches(s)),

	sections: w => names(w, w.doc.getElementById('x'), w.doc.getElementById('v w'),
		w.doc.documentElement, w.doc.head, w.doc.body),
	title: w => w.doc.title,
	setTitle: (w, e, s) => { w.doc.title = s; },

	textBefore: (w, e, i, ...args) => { w.texts[i].before(...args.map(a => node(w, a))); },
	textAfter: (w, e, i, ...args) => { w.texts[i].after(...args.map(a => node(w, a))); },
	textReplaceWith: (w, e, i, ...args) => { w.texts[i].replaceWith(...args.map(a => node(w, a))); },
	textRemove: (w, e, i) => { w.texts[i].remove(); },
	textCloneNode: (w, e, i) => { w.texts.push(w.texts[i].cloneNode()); },
	textSetTextContent: (w, e, i) => { w.texts[i].textContent = 's&'; return w.texts[i].textContent; },
	textNavigate: (w, e, i) => {
		const t = w.texts[i];
		return names(w, t.parentElement, t.nextElementSibling, t.previousElementSibling) +
			` ${t.isConnected} ${t.isEqualNode(w.texts[0])}`;
	},
};

function run(sequences) {
	return sequences.map(({page, calls: list}) => {
		const doc = new DOMParser().parseFromString(page, 'text/html');
		const w = {doc, els: [...doc.querySelectorAll('*')], texts: []};
		for (const walker = doc.createTreeWalker(doc, NodeFilter.SHOW_TEXT); walker.nextNode();) {
			w.texts.push(walker.currentNode);
		}
		const steps = [];
		for (const {name, target, args} of list) {
			if (!calls[name]) throw new Error('unknown call ' + name);
			try {
				steps.push({result: calls[name](w, w.els[target], ...args) ?? '', tree: show(doc)});
			} catch (e) {
				if (!(e instanceof DOMException)) throw e;
				steps.push({threw: true});
				break; // the tree can be half changed now
			}
		}
		return steps;
	});
}
