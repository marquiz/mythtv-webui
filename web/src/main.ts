import { mount } from 'svelte'
import './app.css'
import App from './App.svelte'
import { restoreView } from './lib/login'

// Before the app reads the view from the URL.
restoreView()

const app = mount(App, {
  target: document.getElementById('app')!,
})

export default app
