import { useRef, useState } from 'react'
import Image from '@tiptap/extension-image'
import { NodeViewWrapper, ReactNodeViewRenderer } from '@tiptap/react'
import { defaultMarkdownSerializer } from 'prosemirror-markdown'

const minWidth = 80

const escape = (s) => String(s ?? '').replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')

// ResizableImage is an image with drag handles on its sides. The width is in pixels;
// no width means full width (up to the image's own size).
//
// Markdown has no image size, so a resized image is saved as <img src alt width>.
// Images that were never resized stay plain markdown: ![alt](src).
const ResizableImage = Image.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      width: {
        default: null,
        parseHTML: (el) => {
          const w = parseInt(el.getAttribute('width'), 10)
          return w > 0 ? w : null
        },
        renderHTML: (attrs) => (attrs.width ? { width: attrs.width } : {}),
      },
    }
  },

  addNodeView() {
    return ReactNodeViewRenderer(ImageView)
  },

  addStorage() {
    return {
      markdown: {
        serialize(state, node) {
          const { src, alt, width } = node.attrs
          if (!width) return defaultMarkdownSerializer.nodes.image(state, node)
          state.write(`<img src="${escape(src)}" alt="${escape(alt)}" width="${width}">`)
        },
      },
    }
  },
})

export default ResizableImage

function ImageView({ node, updateAttributes, selected, editor }) {
  const img = useRef(null)
  const [dragWidth, setDragWidth] = useState(null)
  const { src, alt, title, width } = node.attrs

  // The image is centered, so moving one side by dx changes the width by 2 * dx.
  const startResize = (side) => (e) => {
    e.preventDefault()
    e.stopPropagation()
    const startX = e.clientX
    const startWidth = img.current.getBoundingClientRect().width
    const maxWidth = editor.view.dom.clientWidth
    let next = startWidth

    const move = (ev) => {
      const dx = (ev.clientX - startX) * (side === 'right' ? 1 : -1)
      next = Math.round(Math.min(maxWidth, Math.max(minWidth, startWidth + dx * 2)))
      setDragWidth(next)
    }
    const up = () => {
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', up)
      setDragWidth(null)
      // Dragged to the full column: drop the width, so it stays plain markdown.
      updateAttributes({ width: next >= maxWidth ? null : next })
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up)
  }

  const shown = dragWidth ?? width
  const handle = (side) => (
    <span
      className={`image-handle ${side}`}
      onPointerDown={startResize(side)}
      onDoubleClick={() => updateAttributes({ width: null })}
      title="Drag to resize. Double-click for full width."
      aria-hidden="true"
    />
  )

  return (
    <NodeViewWrapper className={`image-view${selected ? ' selected' : ''}`}>
      <span className="image-frame" style={shown ? { width: shown } : undefined}>
        <img ref={img} src={src} alt={alt ?? ''} title={title ?? undefined} draggable="true" data-drag-handle="" />
        {editor.isEditable && (
          <>
            {handle('left')}
            {handle('right')}
            {dragWidth != null && <span className="image-size">{dragWidth}px</span>}
          </>
        )}
      </span>
    </NodeViewWrapper>
  )
}
