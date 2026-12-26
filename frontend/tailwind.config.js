/** @type {import('tailwindcss').Config} */
export default {
	content: ['./src/**/*.{html,js,svelte,ts}'],
	theme: {
		extend: {
			colors: {
				brand: {
					900: '#0b132b',
					800: '#1c2541',
					700: '#3a506b',
					emerald: '#10b981',
					emeraldDark: '#059669'
				}
			}
		}
	},
	plugins: []
};
