import React from "react";

interface RepoItem {
  id: string;
  title: string;
  repoName?: string;
}

interface Props {
  repo?: RepoItem | null;
  departments?: string[];
  users?: string[];
}

const SelectedRepoDep: React.FC<Props> = ({ repo, departments = [], users = [] }) => {
  return (
    <div className="max-w-sm rounded-lg   p-6 shadow-sm ">
      <div className="mb-4 flex items-center justify-between">
        <h5 className="text-xl font-medium dark:text-white">Selected Item</h5>
        <div className="flex gap-2">
          <button type="button" className="px-3 pl-2 py-1.5 text-sm font-medium text-white bg-purple-800 rounded hover:bg-purple-900">+ Create</button>
          <button type="button" className="px-3 py-1.5 text-sm font-medium text-white bg-purple-800 rounded hover:bg-purple-600">Create as group</button>
        </div>
      </div>

      <div className="flex items-baseline text-gray-900 dark:text-white mb-4">
        <span className="text-xl font-extrabold tracking-tight">{repo ? repo.repoName ?? repo.title : "No repo selected"}</span>
      </div>

      <div className="mb-3">
        <h6 className="text-sm font-semibold text-gray-300">Departments</h6>
        {departments.length === 0 ? (
          <div className="text-sm text-gray-500">No departments selected</div>
        ) : (
          <ul className="mt-2 text-gray-500">
            {departments.map((d, i) => (
              <li key={i} className="flex items-center space-x-3">
                <svg
                  className="h-5 w-5  text-purple-500"
                  fill="currentColor"
                  viewBox="0 0 20 20"
                >
                  <path
                    fillRule="evenodd"
                    d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.7-9.3a1 1 0 00-1.4-1.4L9 10.6 7.7 9.3a1 1 0 00-1.4 1.4l2 2a1 1 0 001.4 0l4-4z"
                    clipRule="evenodd"
                  />
                </svg>
                <span className="text-base text-gray-500 dark:text-gray-400">{d}</span>
              </li>
            ))}
          </ul>
        )}
      </div>

      <div className="mb-4">
        <h6 className="text-sm font-semibold text-gray-300">Users</h6>
        {users.length === 0 ? (
          <div className="text-sm text-gray-500">No users selected</div>
        ) : (
          <ul className="mt-2 text-gray-500">
            {users.map((u, i) => (
              <li key={i} className="flex items-center space-x-3">
                <svg
                  className="h-5 w-5 text-purple-500"
                  fill="currentColor"
                  viewBox="0 0 20 20"
                >
                  <path
                    fillRule="evenodd"
                    d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.7-9.3a1 1 0 00-1.4-1.4L9 10.6 7.7 9.3a1 1 0 00-1.4 1.4l2 2a1 1 0 001.4 0l4-4z"
                    clipRule="evenodd"
                  />
                </svg>
                <span className="text-base text-gray-500 dark:text-gray-400">{u}</span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
};

export default SelectedRepoDep;
