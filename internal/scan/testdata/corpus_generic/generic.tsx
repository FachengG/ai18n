const lang = navigator.language
const title = "Welcome title" // want: js_string_assignment
const label = 'Saved changes' // want: js_string_assignment
const nonCopy = "Welcome title"
const badValue = "config.value"
const message: string = "Typed message" // want: js_string_assignment
export function Card(name: string) {
  return (
    <div title="Card tooltip" aria-label="Card label" data-title="Data title" className="box">{/* want: jsx_attribute, jsx_attribute, jsx_attribute */}
      <h1>Card heading</h1>{/* want: jsx_text */}
      <p>Hello {name}</p>{/* want: jsx_text */}
      <button onClick={() => alert("Confirm delete?")}>Delete item</button>{/* want: js_dialog, jsx_text */}
      <pre>Pre code sample</pre>
      <code>Code sample</code>
      <span title="It's fine">Quoted attr</span>{/* want: jsx_text */}
      <img alt={"Computed alt"} />
      <span>{lang === 'zh' ? '中文' : 'English'}</span>
    </div>
  )
}
message.success("Saved successfully") // want: js_toast_message
toast.show('Toast saved') // want: js_toast_message
notification.error("Notification text") // want: js_toast_message
alert(`Template dialog`) // want: js_dialog
confirm('Confirm prompt') // want: js_dialog
prompt("Prompt input") // want: js_dialog
window.alert("Window alert") // want: js_dialog
const title3: string = `Backtick assign` as const
const title4 = "Save & continue"
