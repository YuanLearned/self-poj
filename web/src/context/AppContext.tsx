import { createContext, useContext, useReducer, type ReactNode } from 'react'

interface AppState {
  sidebarCollapsed: boolean
  currentPage: string
}

type Action =
  | { type: 'TOGGLE_SIDEBAR' }
  | { type: 'SET_PAGE'; payload: string }

const initialState: AppState = {
  sidebarCollapsed: false,
  currentPage: 'dashboard',
}

function reducer(state: AppState, action: Action): AppState {
  switch (action.type) {
    case 'TOGGLE_SIDEBAR':
      return { ...state, sidebarCollapsed: !state.sidebarCollapsed }
    case 'SET_PAGE':
      return { ...state, currentPage: action.payload }
    default:
      return state
  }
}

interface AppContextType {
  state: AppState
  dispatch: React.Dispatch<Action>
}

const AppContext = createContext<AppContextType | null>(null)

export function AppProvider({ children }: { children: ReactNode }) {
  const [state, dispatch] = useReducer(reducer, initialState)
  return <AppContext.Provider value={{ state, dispatch }}>{children}</AppContext.Provider>
}

export function useApp() {
  const ctx = useContext(AppContext)
  if (!ctx) throw new Error('useApp must be used within AppProvider')
  return ctx
}
