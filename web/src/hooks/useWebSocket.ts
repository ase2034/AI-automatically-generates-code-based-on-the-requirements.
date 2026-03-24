import { useEffect, useRef, useState } from 'react'
import type { StepEvent } from '../types'

export function useWebSocket(projectId: string | null) {
  const [events, setEvents] = useState<StepEvent[]>([])
  const [connected, setConnected] = useState(false)
  const socketRef = useRef<WebSocket | null>(null)

  useEffect(() => {
    if (!projectId) {
      setEvents([])
      setConnected(false)
      return
    }

    let cancelled = false
    let reconnectTimer: number | undefined

    const connect = () => {
      if (cancelled) {
        return
      }

      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const socket = new WebSocket(`${protocol}//${window.location.host}/ws/v1/stream/${projectId}`)
      socketRef.current = socket

      socket.onopen = () => {
        setConnected(true)
      }

      socket.onmessage = (event) => {
        try {
          const next = JSON.parse(event.data) as StepEvent
          setEvents((prev) => [...prev, next])
        } catch {
          // Ignore malformed messages from the server.
        }
      }

      socket.onclose = () => {
        setConnected(false)
        if (!cancelled) {
          reconnectTimer = window.setTimeout(connect, 3000)
        }
      }
    }

    setEvents([])
    connect()

    return () => {
      cancelled = true
      if (reconnectTimer !== undefined) {
        window.clearTimeout(reconnectTimer)
      }
      socketRef.current?.close()
      socketRef.current = null
    }
  }, [projectId])

  return { events, connected }
}
