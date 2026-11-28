import { forwardRef, useImperativeHandle, useRef, useState } from 'react'
import { BubbleMenu, EditorContent, FloatingMenu, useEditor } from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import Link from '@tiptap/extension-link'
import ResizableImage from './ResizableImage.jsx'
import Placeholder from '@tiptap/extension-placeholder'
import Table from '@tiptap/extension-table'
import TableRow from '@tiptap/extension-table-row'
import TableHeader from '@tiptap/extension-table-header'
import TableCell from '@tiptap/extension-table-cell'
import TaskList from '@tiptap/extension-task-list'
import TaskItem from '@tiptap/extension-task-item'
import { Markdown } from 'tiptap-markdown'
import { uploadImage } from '../api.js'

const imageTypes = ['image/png', 'image/jpeg', 'image/gif', 'image/webp']

// insertImages shows each image right away from a local preview, uploads it, then
// swaps the preview for the uploaded URL. pos is where to insert (default: the cursor).
// Uploads run one after another, because each one is a commit.
async function insertImages(editor, files, pos) {
  const images = [...files].filter((f) => imageTypes.includes(f.type))
  if (files.length && !images.length) alert('Only PNG, JPEG, GIF and WebP images can be uploaded.')

  for (const file of images) {
    const preview = URL.createObjectURL(file)
    const node = { type: 'image', attrs: { src: preview, alt: '' } }
    if (pos == null) editor.chain().focus().insertContent(node).run()
    else editor.chain().insertContentAt(pos, node).run()

    let src = null
    try {
      src = await uploadImage(file)
    } catch (err) {
      alert(`Couldn't upload ${file.name}: ${err.message}`)
    }
    replaceImage(editor, preview, src)
    URL.revokeObjectURL(preview)
  }
}

// replaceImage points the image with src from at src to, or removes it when to is null.
function replaceImage(editor, from, to) {
  if (editor.isDestroyed) return
  const { tr } = editor.state
  editor.state.doc.descendants((node, pos) => {
    if (node.type.name !== 'image' || node.attrs.src !== from) return
    if (to) tr.setNodeMarkup(pos, undefined, { ...node.attrs, src: to })
    else tr.delete(pos, pos + node.nodeSize)
    return false
  })
  editor.view.dispatch(tr)
}

function pickImages(editor) {
  const input = document.createElement('input')
  input.type = 'file'
  input.accept = imageTypes.join(',')
  input.multiple = true
  input.onchange = () => insertImages(editor, input.files)
  input.click()
}

const headingLevels = [2, 3, 4]

const extensions = (placeholder) => [
  // The post title is the h1, so the body starts at h2.
  StarterKit.configure({ heading: { levels: headingLevels } }),
  Link.configure({ openOnClick: false, autolink: true }),
  ResizableImage,
  Table,
  TableRow,
  TableHeader,
  TableCell,
  TaskList,
  TaskItem.configure({ nested: true }),
  Placeholder.configure({ placeholder }),
  Markdown.configure({ linkify: true, transformPastedText: true }),
]

// Editor is a Medium style editor that reads and writes markdown.
// Select text to format it. On an empty line, click + to insert a block.
// Call ref.current.getMarkdown() to read the content.
const Editor = forwardRef(function Editor({ initial, onChange, placeholder = 'Tell your story…', className = 'story-body' }, ref) {
  // The paste and drop handlers are made before the editor exists, so they read it from here.
  const editorRef = useRef(null)
  const editor = useEditor({
    extensions: extensions(placeholder),
    content: initial,
    editorProps: {
      attributes: { class: className, 'aria-label': placeholder },
      // Pasted or dropped image files are uploaded to the repo.
      handlePaste: (_view, event) => {
        const files = event.clipboardData?.files
        if (!files?.length) return false
        insertImages(editorRef.current, files)
        return true
      },
      handleDrop: (view, event, _slice, moved) => {
        const files = event.dataTransfer?.files
        if (moved || !files?.length) return false
        const at = view.posAtCoords({ left: event.clientX, top: event.clientY })
        event.preventDefault()
        insertImages(editorRef.current, files, at?.pos)
        return true
      },
    },
    onUpdate: () => onChange?.(),
  })
  editorRef.current = editor

  useImperativeHandle(ref, () => ({ getMarkdown: () => editor?.storage.markdown.getMarkdown() ?? '' }), [editor])

  // Keep everything inside one wrapper element. The popup library moves the menus out
  // of this element; if they were direct children of the parent, React would crash when
  // the editor unmounts (for example when the profile bio reloads after an import).
  return (
    <div className="editor">
      {editor && (
        <>
          <BubbleMenu editor={editor} tippyOptions={{ duration: 120 }} className="bubble">
            <FormatButtons editor={editor} />
          </BubbleMenu>
          <FloatingMenu editor={editor} tippyOptions={{ duration: 120, placement: 'left' }}>
            <InsertMenu editor={editor} />
          </FloatingMenu>
        </>
      )}
      <EditorContent editor={editor} />
    </div>
  )
})

export default Editor

function FormatButtons({ editor }) {
  const chain = () => editor.chain().focus()
  const setLink = () => {
    const prev = editor.getAttributes('link').href ?? ''
    const href = prompt('Paste or type a link (leave empty to remove)', prev)
    if (href === null) return
    if (href === '') chain().extendMarkRange('link').unsetLink().run()
    else chain().extendMarkRange('link').setLink({ href }).run()
  }

  const buttons = [
    { label: <b>B</b>, title: 'Bold', on: editor.isActive('bold'), run: () => chain().toggleBold().run() },
    { label: <i className="serif">i</i>, title: 'Italic', on: editor.isActive('italic'), run: () => chain().toggleItalic().run() },
    { label: <LinkIcon />, title: 'Link', on: editor.isActive('link'), run: setLink },
    ...headingLevels.map((level, i) => ({
      label: <span className="heading-label">H{level}</span>,
      title: `Heading ${level}`,
      on: editor.isActive('heading', { level }),
      run: () => chain().toggleHeading({ level }).run(),
      divider: i === 0,
    })),
    { label: <span className="serif quote">“</span>, title: 'Quote', on: editor.isActive('blockquote'), run: () => chain().toggleBlockquote().run(), divider: true },
    { label: <span className="mono">{'</>'}</span>, title: 'Inline code', on: editor.isActive('code'), run: () => chain().toggleCode().run() },
  ]

  return buttons.map((b) => (
    <button
      key={b.title}
      type="button"
      title={b.title}
      aria-label={b.title}
      aria-pressed={b.on}
      className={b.divider ? 'with-divider' : undefined}
      onClick={b.run}
    >
      {b.label}
    </button>
  ))
}

function InsertMenu({ editor }) {
  const [open, setOpen] = useState(false)
  const chain = () => editor.chain().focus()
  const run = (fn) => () => {
    fn()
    setOpen(false)
  }

  const addImageByURL = () => {
    const src = prompt('Image URL')
    if (src) chain().setImage({ src, alt: prompt('Describe the image (alt text)') ?? '' }).run()
  }

  const items = [
    ...headingLevels.map((level) => ({ title: `Heading ${level}`, text: `H${level}`, run: () => chain().setHeading({ level }).run() })),
    { title: 'Upload image', icon: <path d="M4 5h16v14H4zM4 15l4-4 4 4 3-3 5 5M15 9h.01" />, run: () => pickImages(editor) },
    { title: 'Image from URL', icon: <path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" />, run: addImageByURL },
    { title: 'Code block', icon: <path d="M8 8l-4 4 4 4M16 8l4 4-4 4M13 6l-2 12" />, run: () => chain().toggleCodeBlock().run() },
    { title: 'Bullet list', icon: <path d="M9 6h11M9 12h11M9 18h11M4.5 6h.01M4.5 12h.01M4.5 18h.01" />, run: () => chain().toggleBulletList().run() },
    { title: 'Numbered list', icon: <path d="M10 6h10M10 12h10M10 18h10M4 5h1v4M4 15h2l-2 3h2" />, run: () => chain().toggleOrderedList().run() },
    { title: 'Task list', icon: <path d="M4 5h4v4H4zM4 15h4v4H4zM12 7h8M12 17h8M5 7l1 1 2-2" />, run: () => chain().toggleTaskList().run() },
    { title: 'Table', icon: <path d="M4 5h16v14H4zM4 10h16M4 15h16M10 5v14" />, run: () => chain().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run() },
    { title: 'Divider', icon: <path d="M4 12h16M8 8h.01M12 8h.01M16 8h.01" />, run: () => chain().setHorizontalRule().run() },
  ]

  return (
    <div className="insert">
      <button type="button" className={`insert-toggle${open ? ' open' : ''}`} onClick={() => setOpen(!open)} aria-label="Add a block" aria-expanded={open}>
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
      </button>
      {open &&
        items.map((i) => (
          <button key={i.title} type="button" className="insert-item" title={i.title} aria-label={i.title} onClick={run(i.run)}>
            {i.text ? (
              <span className="heading-label" aria-hidden="true">{i.text}</span>
            ) : (
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{i.icon}</svg>
            )}
          </button>
        ))}
    </div>
  )
}

function LinkIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" aria-hidden="true">
      <path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" />
    </svg>
  )
}
