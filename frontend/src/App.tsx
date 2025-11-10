import React, { useState, useEffect } from 'react';

interface Task {
  id: number;
  title: string;
  description: string;
  completed: boolean;
}

const App: React.FC = () => {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [newTask, setNewTask] = useState({ title: '', description: '' });
  const [editingTask, setEditingTask] = useState<Task | null>(null);

  useEffect(() => {
    fetchTasks();
  }, []);

  const fetchTasks = async () => {
    try {
      setLoading(true);
      setError(null);
      const response = await fetch('http://localhost:8080/api/tasks');
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
      const data = await response.json();
      setTasks(data || []);
    } catch (error) {
      console.error('Error fetching tasks:', error);
      setError('Failed to load tasks. Please check if the backend is running.');
      setTasks([]);
    } finally {
      setLoading(false);
    }
  };

  const createTask = async () => {
    if (!newTask.title.trim()) return;
    try {
      const response = await fetch('http://localhost:8080/api/tasks', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newTask),
      });
      if (response.ok) {
        setNewTask({ title: '', description: '' });
        fetchTasks();
      }
    } catch (error) {
      console.error('Error creating task:', error);
    }
  };

  const updateTask = async (task: Task) => {
    try {
      const response = await fetch(`http://localhost:8080/api/tasks/${task.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(task),
      });
      if (response.ok) {
        setEditingTask(null);
        fetchTasks();
      }
    } catch (error) {
      console.error('Error updating task:', error);
    }
  };

  const deleteTask = async (id: number) => {
    try {
      const response = await fetch(`http://localhost:8080/api/tasks/${id}`, {
        method: 'DELETE',
      });
      if (response.ok) {
        fetchTasks();
      }
    } catch (error) {
      console.error('Error deleting task:', error);
    }
  };

  const toggleComplete = async (task: Task) => {
    await updateTask({ ...task, completed: !task.completed });
  };

  return (
    <div className="app">
      <header className="header">
        <h1>Task Manager</h1>
      </header>
      <main className="main">
        <div className="task-form">
          <input
            type="text"
            placeholder="Task title"
            value={newTask.title}
            onChange={(e) => setNewTask({ ...newTask, title: e.target.value })}
            className="input"
          />
          <input
            type="text"
            placeholder="Task description (optional)"
            value={newTask.description}
            onChange={(e) => setNewTask({ ...newTask, description: e.target.value })}
            className="input"
          />
          <button onClick={createTask} className="button primary">Add Task</button>
        </div>
        <div className="task-list">
          {loading ? (
            <div className="loading">Loading tasks...</div>
          ) : error ? (
            <div className="error">{error}</div>
          ) : tasks.length === 0 ? (
            <div className="empty-state">No tasks yet. Add your first task above!</div>
          ) : (
            tasks.map((task) => (
              <div key={task.id} className={`task-item ${task.completed ? 'completed' : ''}`}>
                {editingTask?.id === task.id ? (
                  <div className="edit-form">
                    <input
                      type="text"
                      value={editingTask.title}
                      onChange={(e) => setEditingTask({ ...editingTask, title: e.target.value })}
                      className="input"
                    />
                    <input
                      type="text"
                      value={editingTask.description}
                      onChange={(e) => setEditingTask({ ...editingTask, description: e.target.value })}
                      className="input"
                    />
                    <button onClick={() => updateTask(editingTask)} className="button primary">Save</button>
                    <button onClick={() => setEditingTask(null)} className="button secondary">Cancel</button>
                  </div>
                ) : (
                  <>
                    <div className="task-content">
                      <h3 className="task-title">{task.title}</h3>
                      {task.description && <p className="task-description">{task.description}</p>}
                    </div>
                    <div className="task-actions">
                      <button onClick={() => toggleComplete(task)} className="button secondary">
                        {task.completed ? 'Uncomplete' : 'Complete'}
                      </button>
                      <button onClick={() => setEditingTask(task)} className="button secondary">Edit</button>
                      <button onClick={() => deleteTask(task.id)} className="button danger">Delete</button>
                    </div>
                  </>
                )}
              </div>
            ))
          )}
        </div>
      </main>
    </div>
  );
};

export default App;
