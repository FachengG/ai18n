export function App({ name }) {
  return (
    <div>
      <p>Hello {name}</p>{/* want: jsx_text */}
      <p>{name} saves</p>{/* want: jsx_text */}
      <p>Hello {name} and welcome</p>{/* want: jsx_text, jsx_text */}
      <p>Plain text only</p>{/* want: jsx_text */}
    </div>
  )
}
